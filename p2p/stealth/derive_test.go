package stealth

import (
	"bytes"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

// TestRoundTrip_PublisherDerivesWorkerScansRecovers is the
// load-bearing correctness test for the package. It exercises the
// full ERC-5564 SECP256k1 recipe in three roles in one test:
//
//   - Worker bootstrap: generate (s, S) and (v, V), pack the meta.
//   - Publisher per-payment: DeriveStealthAddress(meta) returns
//     a stealth address + ephemeral pubkey + view tag.
//   - Worker scan: MatchAnnouncement with the worker's (s, v)
//     recovers the same stealth address AND a usable spending key.
//
// Plus: the recovered spending key's public key MUST equal the
// announced stealth address — the cryptographic invariant that
// makes the whole scheme work.
func TestRoundTrip_PublisherDerivesWorkerScansRecovers(t *testing.T) {
	// Worker bootstrap.
	spending, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate spending key: %v", err)
	}
	viewing, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate viewing key: %v", err)
	}
	meta, err := PackMetaAddress(&spending.PublicKey, &viewing.PublicKey)
	if err != nil {
		t.Fatalf("PackMetaAddress: %v", err)
	}

	// Publisher derives.
	ann, err := DeriveStealthAddress(meta)
	if err != nil {
		t.Fatalf("DeriveStealthAddress: %v", err)
	}
	if len(ann.EphemeralPubKey) != compressedPubKeyLen {
		t.Fatalf("ephemeral pubkey wrong length: %d", len(ann.EphemeralPubKey))
	}

	// Build the on-wire event shape the worker would see.
	event := AnnouncementEvent{
		SchemeID:        SchemeSECP256K1,
		StealthAddress:  ann.StealthAddress,
		EphemeralPubKey: ann.EphemeralPubKey,
		Metadata:        []byte{ann.ViewTag, 0xde, 0xad, 0xbe, 0xef}, // view tag + app payload
	}

	// Worker scans.
	match, err := MatchAnnouncement(spending, viewing, event)
	if err != nil {
		t.Fatalf("MatchAnnouncement: %v", err)
	}
	if match == nil {
		t.Fatalf("expected match, got nil")
	}
	if match.StealthAddress != ann.StealthAddress {
		t.Errorf("recovered stealth address mismatch:\n  publisher: %s\n  worker:    %s",
			ann.StealthAddress.Hex(), match.StealthAddress.Hex())
	}
	if match.ViewTag != ann.ViewTag {
		t.Errorf("view tag mismatch: publisher=%02x worker=%02x", ann.ViewTag, match.ViewTag)
	}

	// THE invariant: the recovered private key's address must
	// equal the announced stealth address. Without this, the
	// worker can't spend the funds.
	recoveredAddr := crypto.PubkeyToAddress(match.SpendingKey.PublicKey)
	if recoveredAddr != ann.StealthAddress {
		t.Errorf("recovered spending key does NOT match stealth address:\n  recovered: %s\n  expected:  %s",
			recoveredAddr.Hex(), ann.StealthAddress.Hex())
	}
}

func TestScan_ViewTagShortCircuits(t *testing.T) {
	spending, _ := crypto.GenerateKey()
	viewing, _ := crypto.GenerateKey()
	meta, _ := PackMetaAddress(&spending.PublicKey, &viewing.PublicKey)
	ann, _ := DeriveStealthAddress(meta)

	// Flip the view tag — must NOT match (cheap path).
	wrongTag := AnnouncementEvent{
		SchemeID:        SchemeSECP256K1,
		StealthAddress:  ann.StealthAddress, // address is still ours…
		EphemeralPubKey: ann.EphemeralPubKey,
		Metadata:        []byte{^ann.ViewTag}, // …but the tag is wrong
	}
	match, err := MatchAnnouncement(spending, viewing, wrongTag)
	if err != nil {
		t.Fatalf("MatchAnnouncement: %v", err)
	}
	if match != nil {
		t.Errorf("expected nil match when view tag differs, got %+v", match)
	}
}

func TestScan_StrangersAddressNoMatch(t *testing.T) {
	// A different (S, V) pair from the one we'll scan with.
	strangerSpending, _ := crypto.GenerateKey()
	strangerViewing, _ := crypto.GenerateKey()
	strangerMeta, _ := PackMetaAddress(&strangerSpending.PublicKey, &strangerViewing.PublicKey)
	strangerAnn, _ := DeriveStealthAddress(strangerMeta)

	mySpending, _ := crypto.GenerateKey()
	myViewing, _ := crypto.GenerateKey()

	ev := AnnouncementEvent{
		SchemeID:        SchemeSECP256K1,
		StealthAddress:  strangerAnn.StealthAddress,
		EphemeralPubKey: strangerAnn.EphemeralPubKey,
		Metadata:        []byte{strangerAnn.ViewTag},
	}
	match, err := MatchAnnouncement(mySpending, myViewing, ev)
	if err != nil {
		t.Fatalf("MatchAnnouncement: %v", err)
	}
	if match != nil {
		t.Errorf("expected nil match for a stranger's announcement, got %+v", match)
	}
}

func TestScan_BatchPreservesOrderAndFiltersForeign(t *testing.T) {
	mySpending, _ := crypto.GenerateKey()
	myViewing, _ := crypto.GenerateKey()
	myMeta, _ := PackMetaAddress(&mySpending.PublicKey, &myViewing.PublicKey)

	// Build 5 events: alternating mine / stranger.
	events := make([]AnnouncementEvent, 0, 5)
	wantMatches := 0
	for i := 0; i < 5; i++ {
		var ann Announcement
		var err error
		if i%2 == 0 {
			ann, err = DeriveStealthAddress(myMeta)
			wantMatches++
		} else {
			stranger, _ := crypto.GenerateKey()
			strangerView, _ := crypto.GenerateKey()
			strangerMeta, _ := PackMetaAddress(&stranger.PublicKey, &strangerView.PublicKey)
			ann, err = DeriveStealthAddress(strangerMeta)
		}
		if err != nil {
			t.Fatalf("derive: %v", err)
		}
		events = append(events, AnnouncementEvent{
			SchemeID:        SchemeSECP256K1,
			StealthAddress:  ann.StealthAddress,
			EphemeralPubKey: ann.EphemeralPubKey,
			Metadata:        []byte{ann.ViewTag},
		})
	}

	matches, err := Scan(mySpending, myViewing, events)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(matches) != wantMatches {
		t.Errorf("matches: got %d, want %d", len(matches), wantMatches)
	}
	// Cross-check each match by re-running address derivation
	// from the recovered key.
	for i, m := range matches {
		addr := crypto.PubkeyToAddress(m.SpendingKey.PublicKey)
		if addr != m.StealthAddress {
			t.Errorf("match[%d]: recovered key address %s != stealth address %s",
				i, addr.Hex(), m.StealthAddress.Hex())
		}
	}
}

func TestPackUnpack_RoundTrip(t *testing.T) {
	spending, _ := crypto.GenerateKey()
	viewing, _ := crypto.GenerateKey()
	meta, err := PackMetaAddress(&spending.PublicKey, &viewing.PublicKey)
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	s, v, err := UnpackMetaAddress(meta)
	if err != nil {
		t.Fatalf("unpack: %v", err)
	}
	// Compare via compressed bytes (pubkey *big.Int fields may
	// differ in internal capacity but encode identically).
	if !bytes.Equal(crypto.CompressPubkey(s), crypto.CompressPubkey(&spending.PublicKey)) {
		t.Error("spending pubkey changed across pack/unpack")
	}
	if !bytes.Equal(crypto.CompressPubkey(v), crypto.CompressPubkey(&viewing.PublicKey)) {
		t.Error("viewing pubkey changed across pack/unpack")
	}
}

func TestParseMetaAddress_AcceptsAllForms(t *testing.T) {
	spending, _ := crypto.GenerateKey()
	viewing, _ := crypto.GenerateKey()
	meta, _ := PackMetaAddress(&spending.PublicKey, &viewing.PublicKey)
	canon := meta.String()

	cases := []string{
		canon,                                    // st:eth:0x...
		canon[len(MetaAddressPrefix):],           // 0x...
		canon[len(MetaAddressPrefix)+len("0x"):], // bare hex
	}
	for _, in := range cases {
		got, err := ParseMetaAddress(in)
		if err != nil {
			t.Errorf("ParseMetaAddress(%q): %v", in, err)
			continue
		}
		if got != meta {
			t.Errorf("ParseMetaAddress(%q): roundtrip mismatch", in)
		}
	}
}

func TestParseMetaAddress_RejectsBadInputs(t *testing.T) {
	for _, in := range []string{
		"",
		"st:eth:0x",
		"st:eth:0xdeadbeef",
		"st:eth:0x" + zeroes(MetaAddressLen*2-1), // one too short
		"st:eth:0x" + zeroes(MetaAddressLen*2+1), // one too long
		"st:eth:0xzz" + zeroes(MetaAddressLen*2-2), // non-hex
	} {
		if _, err := ParseMetaAddress(in); err == nil {
			t.Errorf("ParseMetaAddress(%q): expected error, got nil", in)
		}
	}
}

func zeroes(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = '0'
	}
	return string(b)
}
