package credentialstore

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

// randKeyB64 returns a fresh base64-encoded 32-byte key.
func randKeyB64(t *testing.T) string {
	t.Helper()
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(key)
}

// storeWithRing builds a Store backed only by an in-memory key ring (no
// pool). This exercises the crypto/rotation surface without needing a
// Postgres container — the DB-backed CRUD tests in store_test.go cover the
// persistence path under Docker.
func storeWithRing(t *testing.T, versions ...int) *Store {
	t.Helper()
	ring := make(keyRing)
	for _, v := range versions {
		aead, err := decodeAEADKey("test", randKeyB64(t))
		if err != nil {
			t.Fatalf("decodeAEADKey: %v", err)
		}
		ring[v] = aead
	}
	writeVersion := versions[len(versions)-1]
	return &Store{ring: ring, writeVersion: writeVersion}
}

// TestKeyRingRoundTrip is the basic seal/open round-trip under a single key.
func TestKeyRingRoundTrip(t *testing.T) {
	s := storeWithRing(t, 1)
	ad := aad("id-1", "name-1", "apiKey")
	blob, err := s.encrypt([]byte(`{"secret":"value"}`), ad)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	pt, err := s.decryptVersion(blob, 1, ad)
	if err != nil {
		t.Fatalf("decryptVersion: %v", err)
	}
	if string(pt) != `{"secret":"value"}` {
		t.Fatalf("round-trip mismatch: got %q", pt)
	}
}

// TestKeyRingWrongAADFails proves the AAD binding still holds with the ring.
func TestKeyRingWrongAADFails(t *testing.T) {
	s := storeWithRing(t, 1)
	blob, err := s.encrypt([]byte("payload"), aad("id-1", "name-1", "apiKey"))
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	// Decrypt with a different row's AAD — must fail tag verification.
	if _, err := s.decryptVersion(blob, 1, aad("id-2", "name-2", "apiKey")); err == nil {
		t.Fatal("expected AAD-mismatch failure, got nil")
	}
}

// TestKeyRingRotationDecryptsBothVersions is the core rotation property: a
// store whose ring holds BOTH v1 (old, decrypt-only) and v2 (new, write) can
// decrypt a blob sealed under v1 AND a blob sealed under v2, while new writes
// land on v2.
func TestKeyRingRotationDecryptsBothVersions(t *testing.T) {
	// Phase 1: only v1 exists; write under v1.
	v1Store := storeWithRing(t, 1)
	ad := aad("id-9", "name-9", "oauth2")
	v1Blob, err := v1Store.encrypt([]byte("v1-secret"), ad)
	if err != nil {
		t.Fatalf("v1 encrypt: %v", err)
	}

	// Phase 2: promote v2 to the write key while keeping v1 in the ring for
	// decrypt. Reuse v1Store's v1 AEAD so the v1 blob is still decryptable.
	v2aead, err := decodeAEADKey("test", randKeyB64(t))
	if err != nil {
		t.Fatal(err)
	}
	rotating := &Store{
		ring:         keyRing{1: v1Store.ring[1], 2: v2aead},
		writeVersion: 2,
	}

	// v1 blob still decrypts via the v1 key in the ring.
	pt, err := rotating.decryptVersion(v1Blob, 1, ad)
	if err != nil {
		t.Fatalf("rotating store should decrypt v1 blob, got %v", err)
	}
	if string(pt) != "v1-secret" {
		t.Fatalf("v1 plaintext mismatch: %q", pt)
	}

	// New writes go to v2 (the write version).
	if rotating.WriteVersion() != 2 {
		t.Fatalf("WriteVersion=%d want 2", rotating.WriteVersion())
	}
	v2Blob, err := rotating.encrypt([]byte("v2-secret"), ad)
	if err != nil {
		t.Fatalf("v2 encrypt: %v", err)
	}
	pt2, err := rotating.decryptVersion(v2Blob, 2, ad)
	if err != nil {
		t.Fatalf("v2 decrypt: %v", err)
	}
	if string(pt2) != "v2-secret" {
		t.Fatalf("v2 plaintext mismatch: %q", pt2)
	}

	// A v1 blob is NOT decryptable with the v2 key (sanity: versions aren't
	// interchangeable).
	if _, err := rotating.decryptVersion(v1Blob, 2, ad); err == nil {
		t.Fatal("v1 blob should not decrypt under v2 key")
	}
}

// TestKeyRingRetiredVersionUnavailable: once the old key is dropped from the
// ring, its rows report unavailable rather than crashing.
func TestKeyRingRetiredVersionUnavailable(t *testing.T) {
	v1Store := storeWithRing(t, 1)
	ad := aad("id-r", "name-r", "apiKey")
	blob, err := v1Store.encrypt([]byte("old"), ad)
	if err != nil {
		t.Fatal(err)
	}
	// Ring now only has v2; v1 retired.
	retired := storeWithRing(t, 2)
	if _, ok := retired.aeadFor(1); ok {
		t.Fatal("v1 should not be in the retired ring")
	}
	if _, err := retired.decryptVersion(blob, 1, ad); err == nil {
		t.Fatal("expected unavailable for retired version")
	}
}

func TestLoadKeyRing_DefaultVersion(t *testing.T) {
	ResetCipherCacheForTest()
	t.Setenv(envCurrentKey, randKeyB64(t))
	ring, wv, err := loadKeyRing()
	if err != nil {
		t.Fatalf("loadKeyRing: %v", err)
	}
	if wv != defaultKeyVersion {
		t.Errorf("write version=%d want %d", wv, defaultKeyVersion)
	}
	if _, ok := ring[defaultKeyVersion]; !ok {
		t.Errorf("ring missing default version key")
	}
}

func TestLoadKeyRing_WithOldKeysAndVersion(t *testing.T) {
	ResetCipherCacheForTest()
	oldV1 := randKeyB64(t)
	old, _ := json.Marshal(map[string]string{"1": oldV1})
	t.Setenv(envCurrentKey, randKeyB64(t))
	t.Setenv(envKeyVersion, "2")
	t.Setenv(envOldKeys, string(old))

	ring, wv, err := loadKeyRing()
	if err != nil {
		t.Fatalf("loadKeyRing: %v", err)
	}
	if wv != 2 {
		t.Errorf("write version=%d want 2", wv)
	}
	if _, ok := ring[1]; !ok {
		t.Errorf("ring missing old v1 key")
	}
	if _, ok := ring[2]; !ok {
		t.Errorf("ring missing write v2 key")
	}
}

func TestLoadKeyRing_MissingKey(t *testing.T) {
	ResetCipherCacheForTest()
	// Ensure the env var is empty for this process.
	t.Setenv(envCurrentKey, "")
	if _, _, err := loadKeyRing(); err == nil {
		t.Fatal("expected error when current key is missing")
	}
}

func TestLoadKeyRing_OldKeyVersionCollision(t *testing.T) {
	ResetCipherCacheForTest()
	old, _ := json.Marshal(map[string]string{"2": randKeyB64(t)})
	t.Setenv(envCurrentKey, randKeyB64(t))
	t.Setenv(envKeyVersion, "2")
	t.Setenv(envOldKeys, string(old))
	if _, _, err := loadKeyRing(); err == nil {
		t.Fatal("expected collision error when old key reuses the write version")
	}
}

func TestLoadKeyRing_BadOldKeysJSON(t *testing.T) {
	ResetCipherCacheForTest()
	t.Setenv(envCurrentKey, randKeyB64(t))
	t.Setenv(envOldKeys, "{not json")
	if _, _, err := loadKeyRing(); err == nil {
		t.Fatal("expected JSON parse error for malformed old keys")
	}
}

func TestLoadKeyRing_WrongKeyLength(t *testing.T) {
	ResetCipherCacheForTest()
	short := base64.StdEncoding.EncodeToString([]byte("too-short"))
	t.Setenv(envCurrentKey, short)
	if _, _, err := loadKeyRing(); err == nil {
		t.Fatal("expected length error for non-32-byte key")
	}
}

// TestDecodeAEADKey_rejectsAllZeros: the all-zeros key is refused unless the
// dev escape hatch is set.
func TestDecodeAEADKey_rejectsAllZeros(t *testing.T) {
	zeros := base64.StdEncoding.EncodeToString(make([]byte, 32))

	if _, err := decodeAEADKey("test", zeros); err == nil {
		t.Fatal("all-zeros key accepted without the dev escape hatch")
	}

	t.Setenv("CREDENTIAL_ALLOW_INSECURE_KEY", "1")
	if _, err := decodeAEADKey("test", zeros); err != nil {
		t.Fatalf("all-zeros key rejected despite escape hatch: %v", err)
	}
}

// TestDecodeAEADKey_namesHexMistake: a 64-hex-char key (the `openssl rand
// -hex 32` shape older docs recommended) gets an error naming the format
// mistake, not just a length complaint.
func TestDecodeAEADKey_namesHexMistake(t *testing.T) {
	hexKey := "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"
	_, err := decodeAEADKey("test", hexKey)
	if err == nil {
		t.Fatal("48-byte (hex-shaped) key accepted")
	}
	if want := "looks hex-encoded"; !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not mention %q", err, want)
	}
}
