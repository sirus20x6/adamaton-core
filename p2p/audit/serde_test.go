package audit

import (
	"math"
	"strings"
	"testing"
)

func TestSerializeEmbeddingRoundTrip(t *testing.T) {
	in := []float32{0, 1, -1, 3.14, 1e-9, 1e9}
	b := SerializeEmbedding(in)
	if got, want := len(b), len(in)*4; got != want {
		t.Fatalf("serialized length: got %d, want %d", got, want)
	}
	out, err := DeserializeEmbedding(b)
	if err != nil {
		t.Fatalf("deserialize: %v", err)
	}
	if len(out) != len(in) {
		t.Fatalf("round-trip length: got %d, want %d", len(out), len(in))
	}
	for i := range in {
		// Exact equality is correct here: serialize -> deserialize is
		// bit-preserving for non-NaN floats.
		if out[i] != in[i] {
			t.Errorf("round-trip mismatch at %d: got %v, want %v", i, out[i], in[i])
		}
	}
}

func TestSerializeEmbeddingEmpty(t *testing.T) {
	b := SerializeEmbedding(nil)
	if len(b) != 0 {
		t.Fatalf("nil input: expected zero-byte slice, got %d bytes", len(b))
	}
	b2 := SerializeEmbedding([]float32{})
	if len(b2) != 0 {
		t.Fatalf("empty input: expected zero-byte slice, got %d bytes", len(b2))
	}
	out, err := DeserializeEmbedding(b)
	if err != nil {
		t.Fatalf("deserialize empty: %v", err)
	}
	if len(out) != 0 {
		t.Fatalf("deserialize empty: expected empty slice, got len %d", len(out))
	}
}

func TestDeserializeEmbeddingBadLength(t *testing.T) {
	cases := [][]byte{
		{0x00},
		{0x00, 0x00},
		{0x00, 0x00, 0x00},
		{0x00, 0x00, 0x00, 0x00, 0x00},
	}
	for _, b := range cases {
		_, err := DeserializeEmbedding(b)
		if err == nil {
			t.Errorf("expected error for length %d, got nil", len(b))
			continue
		}
		if !strings.Contains(strings.ToLower(err.Error()), "length") {
			t.Errorf("error %q should mention length", err.Error())
		}
	}
}

func TestDeserializeEmbeddingBitwiseLE(t *testing.T) {
	// 1.0 in IEEE-754 LE: 0x3f800000 -> bytes 00 00 80 3f
	// -2.0 in IEEE-754 LE: 0xc0000000 -> bytes 00 00 00 c0
	b := []byte{
		0x00, 0x00, 0x80, 0x3f, // 1.0
		0x00, 0x00, 0x00, 0xc0, // -2.0
	}
	out, err := DeserializeEmbedding(b)
	if err != nil {
		t.Fatalf("deserialize: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("expected 2 floats, got %d", len(out))
	}
	if out[0] != 1.0 {
		t.Errorf("out[0]: got %v, want 1.0 (bits %x)", out[0], math.Float32bits(out[0]))
	}
	if out[1] != -2.0 {
		t.Errorf("out[1]: got %v, want -2.0 (bits %x)", out[1], math.Float32bits(out[1]))
	}

	// And confirm serializing 1.0 produces the canonical bytes.
	got := SerializeEmbedding([]float32{1.0})
	want := []byte{0x00, 0x00, 0x80, 0x3f}
	if len(got) != len(want) {
		t.Fatalf("serialize 1.0: got %d bytes, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("serialize 1.0 byte %d: got %#x, want %#x", i, got[i], want[i])
		}
	}
}

func TestSerializeRerankScoresRoundTrip(t *testing.T) {
	in := []int32{0, 1, -1, 100, -100, math.MaxInt32, math.MinInt32}
	b := SerializeRerankScores(in)
	if got, want := len(b), len(in)*4; got != want {
		t.Fatalf("serialized length: got %d, want %d", got, want)
	}
	out, err := DeserializeRerankScores(b)
	if err != nil {
		t.Fatalf("deserialize: %v", err)
	}
	if len(out) != len(in) {
		t.Fatalf("round-trip length: got %d, want %d", len(out), len(in))
	}
	for i := range in {
		if out[i] != in[i] {
			t.Errorf("round-trip mismatch at %d: got %d, want %d", i, out[i], in[i])
		}
	}
}

func TestSerializeRerankScoresEmpty(t *testing.T) {
	b := SerializeRerankScores(nil)
	if len(b) != 0 {
		t.Fatalf("nil input: expected zero-byte slice, got %d bytes", len(b))
	}
	b2 := SerializeRerankScores([]int32{})
	if len(b2) != 0 {
		t.Fatalf("empty input: expected zero-byte slice, got %d bytes", len(b2))
	}
	out, err := DeserializeRerankScores(b)
	if err != nil {
		t.Fatalf("deserialize empty: %v", err)
	}
	if len(out) != 0 {
		t.Fatalf("deserialize empty: expected empty slice, got len %d", len(out))
	}
}

func TestDeserializeRerankScoresBadLength(t *testing.T) {
	cases := [][]byte{
		{0x00},
		{0x00, 0x00},
		{0x00, 0x00, 0x00},
		{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
	}
	for _, b := range cases {
		_, err := DeserializeRerankScores(b)
		if err == nil {
			t.Errorf("expected error for length %d, got nil", len(b))
			continue
		}
		if !strings.Contains(strings.ToLower(err.Error()), "length") {
			t.Errorf("error %q should mention length", err.Error())
		}
	}
}
