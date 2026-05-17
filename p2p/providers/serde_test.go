package providers

import (
	"bytes"
	"math"
	"math/rand"
	"testing"
)

func TestSerializeEmbeddingRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	v := make([]float32, EmbeddingDim)
	for i := range v {
		v[i] = rng.Float32()*2 - 1
	}
	b := SerializeEmbedding(v)
	if len(b) != EmbeddingDim*4 {
		t.Fatalf("byte length: got %d want %d", len(b), EmbeddingDim*4)
	}
	got, err := DeserializeEmbedding(b)
	if err != nil {
		t.Fatalf("DeserializeEmbedding: %v", err)
	}
	if len(got) != EmbeddingDim {
		t.Fatalf("decoded length: got %d want %d", len(got), EmbeddingDim)
	}
	for i := range v {
		if got[i] != v[i] {
			t.Fatalf("element %d: got %v want %v", i, got[i], v[i])
		}
	}
}

func TestSerializeEmbeddingLittleEndian(t *testing.T) {
	v := make([]float32, EmbeddingDim)
	v[0] = 1.0 // f32 1.0 == 0x3F800000
	b := SerializeEmbedding(v)
	// Little-endian: 0x00, 0x00, 0x80, 0x3F
	want := []byte{0x00, 0x00, 0x80, 0x3F}
	if !bytes.Equal(b[:4], want) {
		t.Fatalf("first four bytes: got %x want %x", b[:4], want)
	}
}

func TestDeserializeEmbeddingWrongLength(t *testing.T) {
	if _, err := DeserializeEmbedding(make([]byte, EmbeddingDim*4-1)); err == nil {
		t.Fatal("expected error on short buffer")
	}
	if _, err := DeserializeEmbedding(make([]byte, EmbeddingDim*4+1)); err == nil {
		t.Fatal("expected error on long buffer")
	}
	if _, err := DeserializeEmbedding(nil); err == nil {
		t.Fatal("expected error on nil buffer")
	}
}

func TestSerializeEmbeddingPanicsOnWrongDim(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on wrong dim")
		}
	}()
	_ = SerializeEmbedding(make([]float32, 16))
}

func TestSerializeRerankScoresRoundTrip(t *testing.T) {
	scores := []int32{0, 1, -1, math.MaxInt32, math.MinInt32, 42, -42}
	b := SerializeRerankScores(scores)
	if len(b) != len(scores)*4 {
		t.Fatalf("byte length: got %d want %d", len(b), len(scores)*4)
	}
	got, err := DeserializeRerankScores(b)
	if err != nil {
		t.Fatalf("DeserializeRerankScores: %v", err)
	}
	if len(got) != len(scores) {
		t.Fatalf("decoded length: got %d want %d", len(got), len(scores))
	}
	for i := range scores {
		if got[i] != scores[i] {
			t.Fatalf("element %d: got %d want %d", i, got[i], scores[i])
		}
	}
}

func TestSerializeRerankEmpty(t *testing.T) {
	b := SerializeRerankScores(nil)
	if len(b) != 0 {
		t.Fatalf("expected empty bytes, got %d", len(b))
	}
	got, err := DeserializeRerankScores(b)
	if err != nil {
		t.Fatalf("DeserializeRerankScores(empty): %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty scores, got %d", len(got))
	}
}

func TestDeserializeRerankScoresBadLength(t *testing.T) {
	if _, err := DeserializeRerankScores([]byte{0, 1, 2}); err == nil {
		t.Fatal("expected error on length not multiple of 4")
	}
	if _, err := DeserializeRerankScores([]byte{0, 1, 2, 3, 4}); err == nil {
		t.Fatal("expected error on length not multiple of 4")
	}
}

func TestL2NormalizeUnitLength(t *testing.T) {
	v := []float32{3, 4, 0, 0}
	if err := l2Normalize(v); err != nil {
		t.Fatalf("l2Normalize: %v", err)
	}
	var sumSq float64
	for _, f := range v {
		sumSq += float64(f) * float64(f)
	}
	norm := math.Sqrt(sumSq)
	if math.Abs(norm-1.0) > 1e-5 {
		t.Fatalf("expected unit length, got %f", norm)
	}
}

func TestL2NormalizeZero(t *testing.T) {
	v := []float32{0, 0, 0, 0}
	if err := l2Normalize(v); err == nil {
		t.Fatal("expected error on zero vector")
	}
}
