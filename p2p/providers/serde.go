// Package providers contains concrete iface.ComputeProvider implementations
// used in the P2P network: HonestMock, MaliciousMock, and BGEHonest.
//
// Wire format (the contract shared with Part 3's audit engine):
//
// Embedding outputs are serialized as little-endian IEEE-754 float32 values,
// EmbeddingDim floats per vector, 4 bytes per float, packed contiguously.
// For a 1024-dim vector that is exactly 4096 bytes. The output of an
// embedding job is a single vector (length EmbeddingDim).
//
// Rerank outputs are serialized as little-endian int32 score values, one
// score per (query, document) pair. The pair ordering is defined by the
// (yet-to-be-defined) payload schema for rerank jobs; the audit engine and
// the provider must agree on that ordering implicitly through the payload.
//
// All decoders strictly enforce length: an embedding blob must be exactly
// EmbeddingDim*4 bytes, and a rerank blob must be a multiple of 4 bytes.
// Any deviation returns an error rather than silently truncating, because
// the audit engine compares vectors element-for-element.
package providers

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// EmbeddingDim is the fixed embedding dimensionality for BGE-M3 in v0.
// It matches octen.EmbedDim. Hard-coded because pgvector(N) needs the dim
// at index-creation time; changing it requires a coordinated migration.
const EmbeddingDim = 1024

// embeddingBytes is the exact byte length of a serialized embedding vector.
const embeddingBytes = EmbeddingDim * 4

// SerializeEmbedding encodes a []float32 vector as a little-endian f32 byte
// slice. The input must have length EmbeddingDim; a panic is preferred over
// a silent length mismatch because the orchestrator/provider boundary is
// internal and the contract is fixed.
func SerializeEmbedding(v []float32) []byte {
	if len(v) != EmbeddingDim {
		panic(fmt.Sprintf("providers: SerializeEmbedding: got %d floats, want %d", len(v), EmbeddingDim))
	}
	out := make([]byte, embeddingBytes)
	for i, f := range v {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(f))
	}
	return out
}

// DeserializeEmbedding decodes a little-endian f32 byte slice produced by
// SerializeEmbedding back into a []float32. Returns an error if the byte
// length is not exactly EmbeddingDim*4.
func DeserializeEmbedding(b []byte) ([]float32, error) {
	if len(b) != embeddingBytes {
		return nil, fmt.Errorf("providers: DeserializeEmbedding: got %d bytes, want %d", len(b), embeddingBytes)
	}
	out := make([]float32, EmbeddingDim)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return out, nil
}

// SerializeRerankScores encodes a []int32 of rerank scores as little-endian
// int32 bytes, one score per (query, doc) pair. The order matches the input
// pair order defined by the rerank job's payload schema.
func SerializeRerankScores(scores []int32) []byte {
	out := make([]byte, len(scores)*4)
	for i, s := range scores {
		binary.LittleEndian.PutUint32(out[i*4:], uint32(s))
	}
	return out
}

// DeserializeRerankScores decodes a little-endian int32 byte slice produced
// by SerializeRerankScores back into a []int32. Returns an error if the byte
// length is not a multiple of 4.
func DeserializeRerankScores(b []byte) ([]int32, error) {
	if len(b)%4 != 0 {
		return nil, fmt.Errorf("providers: DeserializeRerankScores: byte length %d not a multiple of 4", len(b))
	}
	n := len(b) / 4
	out := make([]int32, n)
	for i := 0; i < n; i++ {
		out[i] = int32(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return out, nil
}

// errEmptyVector is returned by helpers that refuse to normalize a zero
// vector (division by zero). Exported helpers in this file shouldn't see it,
// but the providers use the same normalization logic internally.
var errEmptyVector = errors.New("providers: cannot L2-normalize zero vector")

// l2Normalize divides v in place by its L2 norm. If the L2 norm is zero
// (degenerate vector), it returns errEmptyVector and leaves v untouched.
// Cosine similarity expects unit-length vectors, so callers producing
// embedding outputs always normalize before serializing.
func l2Normalize(v []float32) error {
	var sumSq float64
	for _, f := range v {
		sumSq += float64(f) * float64(f)
	}
	if sumSq == 0 {
		return errEmptyVector
	}
	inv := float32(1.0 / math.Sqrt(sumSq))
	for i := range v {
		v[i] *= inv
	}
	return nil
}
