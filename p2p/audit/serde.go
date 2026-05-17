package audit

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Wire format (v0):
//
//   Embedding: little-endian packed IEEE-754 float32. No length prefix, no
//   version tag, no framing. The receipt context (model + declared
//   precision) carries the dimensionality. BGE-M3 = 1024 floats = 4096
//   bytes.
//
//   Rerank scores: little-endian packed int32. Same shape rules.
//
// If we ever add precision-variant outputs (fp16 storage, int8 storage),
// bump to a framed format with a 1-byte header.
//
// Both deserializers reject inputs whose length is not a multiple of 4.

// SerializeEmbedding packs v into a little-endian float32 byte slice.
// A nil or empty slice serializes to a zero-byte slice (not nil).
func SerializeEmbedding(v []float32) []byte {
	out := make([]byte, len(v)*4)
	for i, f := range v {
		binary.LittleEndian.PutUint32(out[i*4:], math.Float32bits(f))
	}
	return out
}

// DeserializeEmbedding parses a little-endian float32 byte slice produced
// by SerializeEmbedding. Returns an error if len(b) is not a multiple of 4.
// A zero-length input returns an empty (non-nil) slice and no error.
func DeserializeEmbedding(b []byte) ([]float32, error) {
	if len(b)%4 != 0 {
		return nil, fmt.Errorf("audit: invalid embedding wire length %d (must be multiple of 4)", len(b))
	}
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return out, nil
}

// SerializeRerankScores packs r into a little-endian int32 byte slice.
// A nil or empty slice serializes to a zero-byte slice (not nil).
func SerializeRerankScores(r []int32) []byte {
	out := make([]byte, len(r)*4)
	for i, n := range r {
		binary.LittleEndian.PutUint32(out[i*4:], uint32(n))
	}
	return out
}

// DeserializeRerankScores parses a little-endian int32 byte slice produced
// by SerializeRerankScores. Returns an error if len(b) is not a multiple
// of 4. A zero-length input returns an empty (non-nil) slice and no error.
func DeserializeRerankScores(b []byte) ([]int32, error) {
	if len(b)%4 != 0 {
		return nil, fmt.Errorf("audit: invalid rerank wire length %d (must be multiple of 4)", len(b))
	}
	out := make([]int32, len(b)/4)
	for i := range out {
		out[i] = int32(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return out, nil
}
