# p2p/audit

Verification engine for the p2p compute network. This README covers only
the **wire format** that crosses the FFI / receipt boundary. See `doc.go`
for the package-level architecture.

## Wire format (v0)

Worker outputs travel through `JobReceipt.Output []byte`. The Audit
engine deserializes them; the BGEHonest provider (Part 1) must produce
matching bytes.

### Embedding output

- Little-endian packed IEEE-754 `float32`.
- **No** length prefix, **no** version tag, **no** framing.
- The model + receipt context carry the dimensionality. BGE-M3 = 1024
  floats = 4096 bytes. The audit engine knows what to expect from the
  job declaration; the wire is just the raw payload.
- `DeserializeEmbedding` rejects inputs whose length is not a multiple
  of 4. Empty input deserializes to an empty (non-nil) slice.

### Rerank scores output

- Little-endian packed `int32`.
- Same rules: no header, no framing, length on the wire is dimensions × 4.
- `DeserializeRerankScores` rejects inputs whose length is not a multiple
  of 4.

### Helpers

```go
SerializeEmbedding(v []float32) []byte
DeserializeEmbedding(b []byte) ([]float32, error)
SerializeRerankScores(r []int32) []byte
DeserializeRerankScores(b []byte) ([]int32, error)
```

Both serializers always return a (possibly empty) non-nil byte slice. Both
deserializers return an error containing the word "length" when the input
byte count is not a multiple of 4.

## Forward path (v1+)

If we add precision-variant outputs (fp16 storage, int8 storage, mixed
precision), bump to a framed format with a 1-byte header tagging the
element type, plus a length / dimensionality field. v0 stays
header-less because every output today is `float32` (embeddings) or
`int32` (ranks) and the dimensions are model-fixed.
