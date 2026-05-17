// posting.go — v1.0 on-chain outcome publishing.
//
// The audit engine remains the authoritative source for replay/control-law
// decisions in v1.0. When wired with an iface.OnchainPoster, every
// finalized outcome is additionally published to the Audit.sol contract
// as a write-through cache: a failed post never invalidates the local
// outcome.
//
// Signing model (v1.0 simplification):
//
//   - A single in-process verifier holds an *ecdsa.PrivateKey, set via
//     WithVerifierKey. The engine signs one (verifier, sig) pair per
//     outcome; the contract's M-of-N quorum check therefore requires the
//     contract to be initialised with quorum=1 in v1.0. Multi-verifier
//     coordination is a v1.x concern.
//
//   - Signing requires a key AND the chain-binding domain (chainID +
//     auditAddr) so the digest matches what Audit.sol recomputes. When a
//     poster is wired but either piece is missing, the engine logs a
//     warning and skips the post — the audit still completes locally.
//
//   - The actual cryptographic Sign step is delegated to a SignerFunc.
//     The default signer uses stdlib crypto/ecdsa, which works for any
//     elliptic.Curve the caller's key was built on. Production callers
//     that need bit-perfect secp256k1 + EIP-191 compatibility supply a
//     SignerFunc backed by go-ethereum's crypto.Sign (kept out of this
//     package so core stays free of the go-ethereum dependency).

package audit

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math/big"

	"golang.org/x/crypto/sha3"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// SignerFunc signs the 32-byte EIP-191 digest of an outcome and returns
// the 65-byte (r || s || v) Ethereum signature. Implementations MUST be
// safe for concurrent use.
type SignerFunc func(hash []byte) ([]byte, error)

// EngineOption configures NewEngine / NewEngineWithSeed.
type EngineOption func(*Engine)

// signingDomain binds the verifier signature to a specific chain +
// contract instance, matching Audit.sol's keccak256(abi.encode(...))
// preimage.
type signingDomain struct {
	chainID *big.Int
	addr    [20]byte
}

// WithVerifierKey installs the engine's verifier private key. When set
// alongside an OnchainPoster, every audited outcome is signed with this
// key before publication. The verifier's on-chain address is derived
// from key.PublicKey via the Ethereum address scheme
// (keccak256(uncompressed pubkey)[12:]); the caller is responsible for
// granting that address VERIFIER_ROLE on Audit.sol.
//
// A nil key with a configured poster downgrades the engine to "audit
// locally, log + skip on-chain" — the same behaviour as having no
// poster at all from the chain's point of view.
func WithVerifierKey(k *ecdsa.PrivateKey) EngineOption {
	return func(e *Engine) { e.verifierKey = k }
}

// WithSigner replaces the default key-based signer. Useful for tests
// (deterministic fake sigs) and for production deployments that wrap
// go-ethereum's crypto.Sign for bit-perfect secp256k1 compatibility.
// When WithSigner is set, WithVerifierKey is still consulted for the
// verifier address derivation passed to PostOutcome.
func WithSigner(s SignerFunc) EngineOption {
	return func(e *Engine) { e.signer = s }
}

// WithSigningDomain binds outcome signatures to a specific (chainID,
// auditAddr) tuple. Without it the engine has no way to compute a
// digest the contract will accept; the post will be skipped with a
// warning. Required for any wiring that targets a live Audit.sol.
func WithSigningDomain(chainID *big.Int, auditAddr [20]byte) EngineOption {
	return func(e *Engine) {
		e.signingDomain = &signingDomain{chainID: new(big.Int).Set(chainID), addr: auditAddr}
	}
}

// withWarnFn is a test-only option that replaces the package's
// fmt.Printf-based warning sink with a structured collector.
func withWarnFn(fn func(string, ...any)) EngineOption {
	return func(e *Engine) { e.warnFn = fn }
}

// SetOnchainPoster wires (or replaces) the optional on-chain outcome
// publisher. A nil poster disables on-chain publishing — this is the
// default. Safe to call concurrently with audits; in-flight publishes
// continue against the previous poster.
func (e *Engine) SetOnchainPoster(p iface.OnchainPoster) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.poster = p
}

// tryPostOutcome is called from performAudit after the local outcome
// has been recorded. Best-effort: any failure is logged and swallowed.
func (e *Engine) tryPostOutcome(outcome types.AuditOutcome) {
	e.mu.RLock()
	poster := e.poster
	key := e.verifierKey
	signer := e.signer
	domain := e.signingDomain
	warn := e.warnFn
	e.mu.RUnlock()

	if poster == nil {
		return
	}
	if key == nil {
		warn("audit: on-chain poster set but verifier key not configured; skipping on-chain post for outcome %s", outcome.JobID)
		return
	}
	if domain == nil {
		warn("audit: on-chain poster set but signing domain not configured; skipping on-chain post for outcome %s", outcome.JobID)
		return
	}

	if signer == nil {
		signer = defaultSigner(key)
	}

	verifierAddr := ethAddressFromPublicKey(&key.PublicKey)
	verifierID := types.NodeID(hexAddress(verifierAddr))

	digest := outcomeDigest(outcome, domain)
	sig, err := signer(digest)
	if err != nil {
		warn("audit: signing outcome %s for on-chain post: %v", outcome.JobID, err)
		return
	}

	if _, err := poster.PostOutcome(context.Background(), outcome, []types.NodeID{verifierID}, [][]byte{sig}); err != nil {
		warn("audit: posting outcome %s on-chain: %v", outcome.JobID, err)
	}
}

// outcomeDigest reproduces Audit.sol's
//
//	keccak256(abi.encode(chainid, address(this), jobId, worker,
//	                     similarityBps, pass, severityBps))
//
// then wraps it in the EIP-191 ("Ethereum Signed Message") envelope so
// ECDSA.recover on the contract side validates the verifier signature.
func outcomeDigest(o types.AuditOutcome, d *signingDomain) []byte {
	var buf [7 * 32]byte
	// chainid (uint256, BE)
	d.chainID.FillBytes(buf[0:32])
	// address(this) (uint160, left-padded)
	copy(buf[32+12:64], d.addr[:])
	// jobId (bytes32) — keccak of the JobID string
	jobHash := keccak256([]byte(string(o.JobID)))
	copy(buf[64:96], jobHash)
	// worker (address, left-padded). NodeID is a hex string; strip 0x.
	workerAddr := parseHexAddress(string(o.Worker))
	copy(buf[96+12:128], workerAddr[:])
	// similarityBps (uint16, right-aligned in 32 bytes)
	simBps := floatToBpsU16(o.Similarity)
	binary.BigEndian.PutUint16(buf[128+30:160], simBps)
	// pass (bool)
	if o.Pass {
		buf[160+31] = 1
	}
	// severityBps (int16, sign-extended into 32 bytes)
	sevBps := floatToBpsI16(o.Severity)
	encodeInt16Slot(buf[192:224], sevBps)

	raw := keccak256(buf[:])

	// EIP-191: "\x19Ethereum Signed Message:\n32" || raw
	prefix := []byte("\x19Ethereum Signed Message:\n32")
	envelope := make([]byte, 0, len(prefix)+len(raw))
	envelope = append(envelope, prefix...)
	envelope = append(envelope, raw...)
	return keccak256(envelope)
}

// defaultSigner produces a 65-byte (r || s || v) Ethereum-shaped
// signature using stdlib ecdsa.Sign. It works for any curve the key was
// constructed on; bit-perfect secp256k1 compatibility (including
// canonical low-s form and chain-ID-bearing v) requires the caller to
// supply a WithSigner backed by go-ethereum's crypto.Sign.
func defaultSigner(key *ecdsa.PrivateKey) SignerFunc {
	return func(hash []byte) ([]byte, error) {
		if key == nil || key.Curve == nil {
			return nil, errors.New("audit: nil verifier key")
		}
		r, s, err := ecdsa.Sign(rand.Reader, key, hash)
		if err != nil {
			return nil, err
		}
		byteLen := (key.Curve.Params().BitSize + 7) / 8
		sig := make([]byte, 2*byteLen+1)
		rb := r.Bytes()
		sb := s.Bytes()
		copy(sig[byteLen-len(rb):byteLen], rb)
		copy(sig[2*byteLen-len(sb):2*byteLen], sb)
		// v=27 (legacy non-EIP-155). The recovery byte is not produced
		// by stdlib ecdsa.Sign; the default signer omits a meaningful
		// recovery id. Callers that need verifiable recovery MUST wire
		// WithSigner.
		sig[2*byteLen] = 27
		return sig, nil
	}
}

// ethAddressFromPublicKey derives the Ethereum address (20 bytes) from
// an ECDSA public key: keccak256(uncompressed_pubkey[1:])[12:].
func ethAddressFromPublicKey(pub *ecdsa.PublicKey) [20]byte {
	var out [20]byte
	if pub == nil || pub.Curve == nil || pub.X == nil || pub.Y == nil {
		return out
	}
	uncompressed := elliptic.Marshal(pub.Curve, pub.X, pub.Y)
	if len(uncompressed) <= 1 {
		return out
	}
	h := keccak256(uncompressed[1:])
	copy(out[:], h[12:32])
	return out
}

// hexAddress renders a 20-byte address as "0x" + lowercase hex. Used
// to populate the types.NodeID strings PostOutcome expects.
func hexAddress(a [20]byte) string {
	return "0x" + hex.EncodeToString(a[:])
}

// parseHexAddress accepts "0x..." or bare hex and returns the 20-byte
// address. Unparseable input yields the zero address (the contract will
// reject it on submission, surfacing as a posting error in telemetry).
func parseHexAddress(s string) [20]byte {
	var out [20]byte
	if len(s) >= 2 && (s[0:2] == "0x" || s[0:2] == "0X") {
		s = s[2:]
	}
	if len(s) != 40 {
		return out
	}
	dst, err := hex.DecodeString(s)
	if err != nil {
		return out
	}
	copy(out[:], dst)
	return out
}

// floatToBpsU16 clamps a [0..1] float to uint16 basis points.
// Out-of-range inputs saturate at 0 / 10_000.
func floatToBpsU16(f float64) uint16 {
	if f <= 0 || f != f { // negative or NaN
		return 0
	}
	if f >= 1 {
		return 10_000
	}
	return uint16(f * 10_000)
}

// floatToBpsI16 clamps a [-1..1] float to signed int16 basis points.
func floatToBpsI16(f float64) int16 {
	if f != f { // NaN
		return 0
	}
	if f <= -1 {
		return -10_000
	}
	if f >= 1 {
		return 10_000
	}
	return int16(f * 10_000)
}

// encodeInt16Slot writes v into a 32-byte slot, sign-extending negatives
// into the leading bytes (matches Solidity's int256 encoding).
func encodeInt16Slot(dst []byte, v int16) {
	_ = dst[31]
	if v < 0 {
		for i := 0; i < 30; i++ {
			dst[i] = 0xff
		}
	}
	binary.BigEndian.PutUint16(dst[30:32], uint16(v))
}

// keccak256 returns the 32-byte Keccak-256 digest of in.
func keccak256(in []byte) []byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(in)
	return h.Sum(nil)
}
