package credentialstore

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/sirupsen/logrus"
	logrustest "github.com/sirupsen/logrus/hooks/test"

	"github.com/sirus20x6/adamaton-core/metrics"
	"github.com/sirus20x6/adamaton-core/pgutil"
)

// setTestKey installs a fresh random 32-byte key in the env var and resets
// the package-level cipher cache so loadCipher() will read the new key.
// Without the cache reset, the second NewStore in a test process would
// silently reuse whatever key the FIRST test produced.
func setTestKey(t *testing.T) string {
	t.Helper()
	ResetCipherCacheForTest()
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(key)
	t.Setenv("CREDENTIAL_ENCRYPTION_KEY", encoded)
	return encoded
}

// skipIfNoDocker is the docker-availability gate used by every test that
// constructs a Store (which now requires a real paradedb container via
// pgutil.TestDSN).
func skipIfNoDocker(t *testing.T) {
	t.Helper()
	if os.Getenv("GOGENTS_SKIP_DOCKER_TESTS") != "" {
		t.Skip("GOGENTS_SKIP_DOCKER_TESTS set")
	}
}

// freshTestDSN returns a DSN to a fresh database, dropped on cleanup.
// Bundles the docker skip check so callers don't have to repeat it.
func freshTestDSN(t *testing.T) string {
	t.Helper()
	skipIfNoDocker(t)
	return pgutil.TestDSN(t)
}

func newTestStore(t *testing.T) *Store {
	t.Helper()
	setTestKey(t)
	s, err := NewStore(freshTestDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCreateAndList(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()

	cred, err := s.Create("My API Key", "apiKey", `{"key":"sk-test-123"}`)
	if err != nil {
		t.Fatal(err)
	}
	if cred.ID == "" || cred.Name != "My API Key" {
		t.Fatalf("unexpected credential: %+v", cred)
	}

	creds, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(creds) != 1 {
		t.Fatalf("expected 1 credential, got %d", len(creds))
	}
	// List should NOT contain decrypted data — it returns []Credential which
	// has no payload field, so this is enforced at the type level.
}

func TestGetDecrypted(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()

	cred, err := s.Create("Test", "apiKey", `secret-value-123`)
	if err != nil {
		t.Fatal(err)
	}

	got, plaintext, err := s.GetDecrypted(cred.ID)
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "secret-value-123" {
		t.Fatalf("decryption failed, got: %q", plaintext)
	}
	if got.ID != cred.ID || got.Name != "Test" {
		t.Fatalf("metadata mismatch: %+v", got)
	}
}

func TestDelete(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()

	cred, err := s.Create("ToDelete", "apiKey", "data")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(cred.ID); err != nil {
		t.Fatal(err)
	}

	if _, _, err := s.GetDecrypted(cred.ID); err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestDeleteNotFound(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()

	if err := s.Delete("nonexistent"); err == nil {
		t.Fatal("expected error")
	}
}

func TestNewStoreRequiresKey(t *testing.T) {
	skipIfNoDocker(t)
	ResetCipherCacheForTest()
	t.Setenv("CREDENTIAL_ENCRYPTION_KEY", "")
	if _, err := NewStore(pgutil.TestDSN(t)); err == nil {
		t.Fatal("expected missing encryption key error")
	}
}

func TestNewStoreRejectsInvalidBase64(t *testing.T) {
	skipIfNoDocker(t)
	ResetCipherCacheForTest()
	t.Setenv("CREDENTIAL_ENCRYPTION_KEY", "this is not base64!!!")
	if _, err := NewStore(pgutil.TestDSN(t)); err == nil {
		t.Fatal("expected base64 decode error")
	}
}

func TestNewStoreRejectsWrongLength(t *testing.T) {
	skipIfNoDocker(t)
	cases := []struct {
		name string
		size int
	}{
		{"16 bytes (AES-128)", 16},
		{"31 bytes", 31},
		{"33 bytes", 33},
		{"64 bytes", 64},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ResetCipherCacheForTest()
			key := make([]byte, tc.size)
			t.Setenv("CREDENTIAL_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString(key))
			if _, err := NewStore(pgutil.TestDSN(t)); err == nil {
				t.Fatal("expected wrong-length key error")
			}
		})
	}
}

func TestEnvVarUnsetAfterRead(t *testing.T) {
	setTestKey(t)
	s, err := NewStore(freshTestDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if v := os.Getenv("CREDENTIAL_ENCRYPTION_KEY"); v != "" {
		t.Fatalf("CREDENTIAL_ENCRYPTION_KEY should be unset after NewStore, got %q", v)
	}
}

// TestMultipleStoresShareCipher confirms that opening two Store instances
// in the same process succeeds — the env var is unset after the first
// read but the AEAD is cached, so the second NewStore reuses it. Without
// the cache, the second NewStore would fail with
// "CREDENTIAL_ENCRYPTION_KEY required".
func TestMultipleStoresShareCipher(t *testing.T) {
	setTestKey(t)
	s1, err := NewStore(freshTestDSN(t))
	if err != nil {
		t.Fatalf("first NewStore failed: %v", err)
	}
	defer s1.Close()

	// Confirm the env var is gone — that's exactly the failure mode the
	// cache fixes. The second NewStore must succeed anyway.
	if v := os.Getenv("CREDENTIAL_ENCRYPTION_KEY"); v != "" {
		t.Fatalf("CREDENTIAL_ENCRYPTION_KEY should be unset, got %q", v)
	}

	s2, err := NewStore(freshTestDSN(t))
	if err != nil {
		t.Fatalf("second NewStore failed (cipher cache regression?): %v", err)
	}
	defer s2.Close()

	// Both stores should encrypt/decrypt independently with the same key.
	credA, err := s1.Create("a", "apiKey", "secret-a")
	if err != nil {
		t.Fatal(err)
	}
	credB, err := s2.Create("b", "apiKey", "secret-b")
	if err != nil {
		t.Fatal(err)
	}

	if _, p, err := s1.GetDecrypted(credA.ID); err != nil || p != "secret-a" {
		t.Fatalf("s1 decrypt: %v %q", err, p)
	}
	if _, p, err := s2.GetDecrypted(credB.ID); err != nil || p != "secret-b" {
		t.Fatalf("s2 decrypt: %v %q", err, p)
	}
}

func TestDuplicateNameRejected(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()

	if _, err := s.Create("dup", "apiKey", "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create("dup", "oauth2", "b"); err == nil {
		t.Fatal("expected UNIQUE(name) violation")
	}
}

func TestUpdateReEncryptsWithFreshNonce(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	s, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	cred, err := s.Create("rotate-me", "apiKey", "v1")
	if err != nil {
		t.Fatal(err)
	}

	first := readEncryptedData(t, dsn, cred.ID)

	if err := s.Update(cred.ID, "v2"); err != nil {
		t.Fatal(err)
	}

	second := readEncryptedData(t, dsn, cred.ID)
	if first == second {
		t.Fatal("expected encrypted_data to change after Update (fresh nonce)")
	}

	_, plaintext, err := s.GetDecrypted(cred.ID)
	if err != nil {
		t.Fatal(err)
	}
	if plaintext != "v2" {
		t.Fatalf("expected updated plaintext, got %q", plaintext)
	}
}

func TestUpdateNotFound(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()

	if err := s.Update("does-not-exist", "x"); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestTamperedCiphertextFailsGenerically(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	s, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}

	cred, err := s.Create("tamper", "apiKey", "secret")
	if err != nil {
		t.Fatal(err)
	}

	// Flip a byte in the ciphertext at the DB level.
	encoded := readEncryptedData(t, dsn, cred.ID)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	// Flip a byte well past the nonce so we hit the ciphertext / tag region.
	raw[len(raw)-1] ^= 0xFF
	tampered := base64.StdEncoding.EncodeToString(raw)
	writeEncryptedData(t, dsn, cred.ID, tampered)

	_, _, err = s.GetDecrypted(cred.ID)
	if !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected ErrCredentialUnavailable, got %v", err)
	}
	s.Close()
}

func TestShortCiphertextFails(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	s, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}

	cred, err := s.Create("short", "apiKey", "secret")
	if err != nil {
		t.Fatal(err)
	}

	// Replace ciphertext with something shorter than the GCM nonce size (12).
	writeEncryptedData(t, dsn, cred.ID, base64.StdEncoding.EncodeToString([]byte{0x01, 0x02}))

	_, _, err = s.GetDecrypted(cred.ID)
	if !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected ErrCredentialUnavailable, got %v", err)
	}
	s.Close()
}

func TestAADBoundToRowIdentity(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	s, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}

	credA, err := s.Create("alpha", "apiKey", "alpha-secret")
	if err != nil {
		t.Fatal(err)
	}
	credB, err := s.Create("beta", "apiKey", "beta-secret")
	if err != nil {
		t.Fatal(err)
	}

	// Sanity: both decrypt cleanly before tampering.
	if _, p, err := s.GetDecrypted(credA.ID); err != nil || p != "alpha-secret" {
		t.Fatalf("pre-swap A: %v %q", err, p)
	}
	if _, p, err := s.GetDecrypted(credB.ID); err != nil || p != "beta-secret" {
		t.Fatalf("pre-swap B: %v %q", err, p)
	}

	// Swap encrypted_data between the two rows at the DB level.
	encA := readEncryptedData(t, dsn, credA.ID)
	encB := readEncryptedData(t, dsn, credB.ID)
	writeEncryptedData(t, dsn, credA.ID, encB)
	writeEncryptedData(t, dsn, credB.ID, encA)

	if _, _, err := s.GetDecrypted(credA.ID); !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected swap on A to fail with ErrCredentialUnavailable, got %v", err)
	}
	if _, _, err := s.GetDecrypted(credB.ID); !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected swap on B to fail with ErrCredentialUnavailable, got %v", err)
	}
	s.Close()
}

// TestAADColliderIsolation verifies the length-prefixed AAD encoding
// rejects pairs that would have collided under the old `id|name|type`
// concatenation.
//
// Old encoding: "id1|foo|bar|baz" matches both
//
//	(id="id1", name="foo|bar", type="baz") and
//	(id="id1", name="foo",     type="bar|baz").
//
// An attacker who can write rows with controlled names/types could
// construct the colliding pair and swap encrypted_data between them.
// With length prefixes, the two AADs differ (4+3, 4+7, 4+3 bytes vs
// 4+3, 4+3, 4+7), so swapping the ciphertext fails AEAD verification.
func TestAADColliderIsolation(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	s, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	// Sanity: under length-prefix encoding these AADs are distinct.
	a1 := aad("id1", "foo|bar", "baz")
	a2 := aad("id1", "foo", "bar|baz")
	if string(a1) == string(a2) {
		t.Fatalf("aad still collides under separator-style payloads: %x == %x", a1, a2)
	}

	// And the actual swap test: build two rows whose old-encoding AADs
	// would have collided, swap their ciphertext, and confirm both fail.
	credA, err := s.Create("foo|bar", "baz", "secret-A")
	if err != nil {
		t.Fatal(err)
	}
	credB, err := s.Create("foo", "bar|baz", "secret-B")
	if err != nil {
		t.Fatal(err)
	}

	encA := readEncryptedData(t, dsn, credA.ID)
	encB := readEncryptedData(t, dsn, credB.ID)

	// Swap ciphertext as in the basic AAD-binding test: the
	// length-prefixed AAD must reject it.
	writeEncryptedData(t, dsn, credA.ID, encB)
	writeEncryptedData(t, dsn, credB.ID, encA)

	if _, _, err := s.GetDecrypted(credA.ID); !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected swap on A to fail (length-prefixed AAD), got %v", err)
	}
	if _, _, err := s.GetDecrypted(credB.ID); !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected swap on B to fail (length-prefixed AAD), got %v", err)
	}
}

func TestWrongKeyFailsToDecrypt(t *testing.T) {
	dsn := freshTestDSN(t)

	setTestKey(t)
	sA, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cred, err := sA.Create("k", "apiKey", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := sA.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen with a different key. setTestKey calls
	// ResetCipherCacheForTest so the new env var is actually read.
	setTestKey(t)
	sB, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer sB.Close()

	if _, _, err := sB.GetDecrypted(cred.ID); !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected ErrCredentialUnavailable with wrong key, got %v", err)
	}
}

// readEncryptedData opens a fresh pool against dsn and reads the
// ciphertext column for the given credential id. Used by tampering /
// inspection tests that bypass the Store layer.
func readEncryptedData(t *testing.T, dsn, id string) string {
	t.Helper()
	pool := tamperPool(t, dsn)
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var enc string
	if err := pool.QueryRow(ctx,
		`SELECT encrypted_data FROM creds.credentials WHERE id = $1`, id,
	).Scan(&enc); err != nil {
		t.Fatal(err)
	}
	return enc
}

// writeEncryptedData simulates an attacker with DB-write access modifying
// the ciphertext column directly.
func writeEncryptedData(t *testing.T, dsn, id, encoded string) {
	t.Helper()
	pool := tamperPool(t, dsn)
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ct, err := pool.Exec(ctx,
		`UPDATE creds.credentials SET encrypted_data = $1 WHERE id = $2`,
		encoded, id,
	)
	if err != nil {
		t.Fatal(err)
	}
	if ct.RowsAffected() != 1 {
		t.Fatalf("expected 1 row updated, got %d", ct.RowsAffected())
	}
}

// tamperPool returns a short-lived pool tests use to mutate rows
// directly, bypassing Store. Equivalent of the old sql.Open(...) helper.
func tamperPool(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	return pool
}

// TestDecryptFailureLogsAndIncrementsMetric verifies the operator-facing
// observability bolt-on: a tampered ciphertext must produce a Warn-level
// log entry AND increment gogents_credential_decrypt_total{result="fail"}.
// We also confirm the success path increments {result="ok"}. The check
// that the log line carries the cred_id (and NOT the plaintext) defends
// the "never log secrets" invariant against a future refactor that might
// widen the log fields.
func TestDecryptFailureLogsAndIncrementsMetric(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)

	logger, hook := logrustest.NewNullLogger()
	logger.SetLevel(logrus.DebugLevel)

	s, err := NewStoreWithLogger(dsn, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	// Reset the global counter so prior tests in the suite don't pollute.
	metrics.CredentialDecrypt.Reset()

	cred, err := s.Create("metrics-test", "apiKey", "the-secret-payload")
	if err != nil {
		t.Fatal(err)
	}

	// Successful decrypt → ok counter, Debug log entry.
	_, p, err := s.GetDecrypted(cred.ID)
	if err != nil || p != "the-secret-payload" {
		t.Fatalf("expected clean decrypt, got %v %q", err, p)
	}
	if got := testutil.ToFloat64(metrics.CredentialDecrypt.WithLabelValues("ok")); got != 1 {
		t.Fatalf("expected ok counter to be 1, got %v", got)
	}

	// Tamper with the ciphertext to force a decrypt failure.
	encoded := readEncryptedData(t, dsn, cred.ID)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xFF
	writeEncryptedData(t, dsn, cred.ID, base64.StdEncoding.EncodeToString(raw))

	hook.Reset()
	_, _, err = s.GetDecrypted(cred.ID)
	if !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected ErrCredentialUnavailable on tampered ciphertext, got %v", err)
	}
	if got := testutil.ToFloat64(metrics.CredentialDecrypt.WithLabelValues("fail")); got != 1 {
		t.Fatalf("expected fail counter to be 1, got %v", got)
	}

	// Find the Warn entry. Must carry cred_id and must NOT carry the secret.
	var warnEntry *logrus.Entry
	for i := range hook.Entries {
		e := &hook.Entries[i]
		if e.Level == logrus.WarnLevel {
			warnEntry = e
			break
		}
	}
	if warnEntry == nil {
		t.Fatal("expected a Warn-level entry on decrypt failure, got none")
	}
	if got, ok := warnEntry.Data["cred_id"]; !ok || got != cred.ID {
		t.Fatalf("warn entry missing or wrong cred_id: %v", warnEntry.Data)
	}
	for k, v := range warnEntry.Data {
		if s, isStr := v.(string); isStr && strings.Contains(s, "the-secret-payload") {
			t.Fatalf("warn entry leaked plaintext in field %q: %q", k, s)
		}
	}
	if strings.Contains(warnEntry.Message, "the-secret-payload") {
		t.Fatalf("warn message leaked plaintext: %q", warnEntry.Message)
	}
}

// TestSetLoggerOnLegacyStore confirms NewStore (no logger) plus a later
// SetLogger combination works the same as NewStoreWithLogger. This
// guards the backward-compat promise: pre-Pass-12 callers don't have to
// switch constructors to get logging.
func TestSetLoggerOnLegacyStore(t *testing.T) {
	setTestKey(t)
	s, err := NewStore(freshTestDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	logger, hook := logrustest.NewNullLogger()
	s.SetLogger(logger)

	if _, err := s.Create("legacy", "apiKey", "v1"); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range hook.AllEntries() {
		if e.Level == logrus.InfoLevel && strings.Contains(e.Message, "credential created") {
			found = true
		}
	}
	if !found {
		t.Fatal("expected SetLogger to plumb subsequent CRUD logs through")
	}
}

// TestErrorMessageGeneric: ErrCredentialUnavailable's message must not
// leak internal detail. If someone refactors and accidentally widens it,
// this reminds them.
func TestErrorMessageGeneric(t *testing.T) {
	msg := ErrCredentialUnavailable.Error()
	for _, leak := range []string{"nonce", "tag", "AAD", "base64", "cipher", "GCM", "AES"} {
		if strings.Contains(strings.ToLower(msg), strings.ToLower(leak)) {
			t.Fatalf("error message %q leaks internal detail %q", msg, leak)
		}
	}
}

// TestMissingRowVsDecryptFailedDistinguishable confirms the public error
// contract documented on ErrCredentialUnavailable: callers can use
// errors.Is to tell "row absent" (sql.ErrNoRows) apart from "row present
// but cannot be decrypted" (ErrCredentialUnavailable). apiserver relies
// on this so it can return 404 vs 500 with the right severity.
//
// Under postgres, pgx.ErrNoRows is translated to sql.ErrNoRows in
// GetDecrypted to preserve this contract bit-identically.
func TestMissingRowVsDecryptFailedDistinguishable(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	s, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	// Missing row → sql.ErrNoRows.
	_, _, err = s.GetDecrypted("does-not-exist")
	if err == nil {
		t.Fatal("expected error for missing row")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for missing row, got %v", err)
	}
	if errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("missing row must NOT be classified as decrypt failure: %v", err)
	}

	// Present row + tampered ciphertext → ErrCredentialUnavailable.
	cred, err := s.Create("present", "apiKey", "secret")
	if err != nil {
		t.Fatal(err)
	}
	encoded := readEncryptedData(t, dsn, cred.ID)
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xFF
	writeEncryptedData(t, dsn, cred.ID, base64.StdEncoding.EncodeToString(raw))

	_, _, err = s.GetDecrypted(cred.ID)
	if !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected ErrCredentialUnavailable for tampered row, got %v", err)
	}
	if errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("decrypt-failed must NOT be classified as missing row: %v", err)
	}
}

// TestKeyVersionSkewEmitsVersionSkewLabel verifies that a row with a
// non-current key_version is counted under result="version_skew", not
// result="fail" — operators alert on "fail" rate but treat
// "version_skew" as a key-rotation signal. The error path still returns
// ErrCredentialUnavailable (rotation is not the caller's problem).
func TestKeyVersionSkewEmitsVersionSkewLabel(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	s, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	cred, err := s.Create("rotate-row", "apiKey", "secret")
	if err != nil {
		t.Fatal(err)
	}

	metrics.CredentialDecrypt.Reset()

	// Forge a key_version with no key in the ring at the DB level. The
	// store's write version is defaultKeyVersion (1); version 99 is not in
	// the ring, so GetDecrypted reports version_skew rather than fail.
	pool := tamperPool(t, dsn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx,
		`UPDATE creds.credentials SET key_version = $1 WHERE id = $2`,
		s.WriteVersion()+98, cred.ID,
	); err != nil {
		t.Fatal(err)
	}
	pool.Close()

	_, _, err = s.GetDecrypted(cred.ID)
	if !errors.Is(err, ErrCredentialUnavailable) {
		t.Fatalf("expected ErrCredentialUnavailable on version skew, got %v", err)
	}

	if got := testutil.ToFloat64(metrics.CredentialDecrypt.WithLabelValues("version_skew")); got != 1 {
		t.Fatalf("expected version_skew counter to be 1, got %v", got)
	}
	if got := testutil.ToFloat64(metrics.CredentialDecrypt.WithLabelValues("fail")); got != 0 {
		t.Fatalf("version skew must not increment fail counter, got %v", got)
	}
}

// TestConcurrentCreatesNoLockErrors stresses the pool under
// concurrent inserts. Under sqlite+WAL this used to require
// serialisation via MaxOpenConns=1 to avoid "database is locked";
// postgres MVCC handles the interleave naturally. The invariant is
// that all 100 rows must land — no lost inserts, no duplicate-key
// errors caused by UUID collision (extremely unlikely but tested).
func TestConcurrentCreatesNoLockErrors(t *testing.T) {
	s := newTestStore(t)
	defer s.Close()

	const goroutines = 100
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			name := fmt.Sprintf("concurrent-cred-%d", n)
			if _, err := s.Create(name, "apiKey", "payload"); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent Create error: %v", err)
	}

	creds, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(creds) != goroutines {
		t.Fatalf("expected %d credentials after concurrent Creates, got %d", goroutines, len(creds))
	}
}

// TestRotateRowsReEncryptsToWriteVersion is the end-to-end key-rotation
// integration test. It writes credentials under v1, then stands up a
// "rotating" Store sharing the same database but with a two-key ring (v1
// decrypt-only + v2 write) and writeVersion=2, runs RotateRows, and asserts
// every row is re-encrypted to v2 and still decrypts to the original
// plaintext. Requires Docker (real Postgres) like the rest of store_test.go.
func TestRotateRowsReEncryptsToWriteVersion(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	v1Store, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer v1Store.Close()

	// Seed two credentials under v1.
	c1, err := v1Store.Create("rot-a", "apiKey", `{"k":"aaa"}`)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := v1Store.Create("rot-b", "oauth2", `{"k":"bbb"}`)
	if err != nil {
		t.Fatal(err)
	}
	if v1Store.WriteVersion() != 1 {
		t.Fatalf("expected initial write version 1, got %d", v1Store.WriteVersion())
	}

	// Build a rotating store: same pool, ring carries the original v1 key
	// (reused from v1Store so v1 rows decrypt) plus a fresh v2 write key.
	v2aead, err := decodeAEADKey("test", randKeyB64(t))
	if err != nil {
		t.Fatal(err)
	}
	rotating := &Store{
		pool:         v1Store.pool,
		ring:         keyRing{1: v1Store.ring[1], 2: v2aead},
		writeVersion: 2,
		logger:       v1Store.logger,
	}

	n, err := rotating.RotateRows()
	if err != nil {
		t.Fatalf("RotateRows: %v", err)
	}
	if n != 2 {
		t.Fatalf("rotated %d rows, want 2", n)
	}

	// Every row should now be on key_version 2.
	pool := tamperPool(t, dsn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var remaining int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM creds.credentials WHERE key_version <> 2`).Scan(&remaining); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	pool.Close()
	if remaining != 0 {
		t.Fatalf("%d rows still not on v2 after rotation", remaining)
	}

	// And the rotating store still decrypts them to the original plaintext.
	for id, want := range map[string]string{c1.ID: `{"k":"aaa"}`, c2.ID: `{"k":"bbb"}`} {
		_, pt, err := rotating.GetDecrypted(id)
		if err != nil {
			t.Fatalf("GetDecrypted(%s) after rotation: %v", id, err)
		}
		if pt != want {
			t.Errorf("GetDecrypted(%s)=%q want %q", id, pt, want)
		}
	}

	// A second rotation pass is a no-op (everything already on v2).
	n2, err := rotating.RotateRows()
	if err != nil {
		t.Fatalf("second RotateRows: %v", err)
	}
	if n2 != 0 {
		t.Fatalf("second pass rotated %d rows, want 0", n2)
	}
}

// TestRotateRowsSkipsUndecryptable verifies RotateRows reports (and does not
// silently drop) rows whose original key is absent from the ring.
func TestRotateRowsSkipsUndecryptable(t *testing.T) {
	dsn := freshTestDSN(t)
	setTestKey(t)
	store, err := NewStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	cred, err := store.Create("rot-orphan", "apiKey", `{"k":"ccc"}`)
	if err != nil {
		t.Fatal(err)
	}

	// Forge a key_version (7) that the ring doesn't hold.
	pool := tamperPool(t, dsn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx,
		`UPDATE creds.credentials SET key_version = 7 WHERE id = $1`, cred.ID); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	pool.Close()

	// Promote a v2 write key; ring lacks v7, so the row can't be rotated.
	v2aead, err := decodeAEADKey("test", randKeyB64(t))
	if err != nil {
		t.Fatal(err)
	}
	rotating := &Store{
		pool:         store.pool,
		ring:         keyRing{1: store.ring[1], 2: v2aead},
		writeVersion: 2,
		logger:       store.logger,
	}
	n, err := rotating.RotateRows()
	if err == nil {
		t.Fatal("expected an error reporting the undecryptable row")
	}
	if n != 0 {
		t.Fatalf("rotated %d rows, want 0 (the only row was undecryptable)", n)
	}
}
