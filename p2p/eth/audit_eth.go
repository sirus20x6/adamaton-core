package eth

import (
	"context"
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// AuditPoster posts finalized audit outcomes to the v1.0 Audit.sol contract.
// It is the on-chain hook the existing in-memory AuditEngine wires up via
// SetOnchainPoster. AuditPoster is NOT itself an AuditEngine — the engine
// stays in pure Go and only calls PostOutcome once its quorum-of-verifiers
// step is finalized off-chain.
//
// AuditPoster is safe for concurrent use; all serialization happens inside
// the underlying Signer's nonce machinery.
type AuditPoster struct {
	client *Client
	signer *Signer
}

// NewAuditPoster builds a poster around the provided client and signer.
// Both pointers may be nil at construction time — a nil signer simply makes
// PostOutcome return ErrNoSigner on first use, which keeps read-only adapter
// configurations safe.
func NewAuditPoster(c *Client, s *Signer) *AuditPoster {
	return &AuditPoster{client: c, signer: s}
}

// jobIDToBytes32 hashes the string JobID into the 32-byte identifier the
// Audit contract uses for outcome lookup. The same helper lives in
// ledger_eth.go (lock/release flows) — they MUST agree byte-for-byte or a
// posted outcome won't unlock the corresponding job escrow on Ledger.sol.
func jobIDToBytes32(id types.JobID) [32]byte {
	var out [32]byte
	h := crypto.Keccak256Hash([]byte(string(id)))
	copy(out[:], h[:32])
	return out
}

// PostOutcome submits a finalized audit outcome to Audit.postOutcome and
// waits for the receipt. Returns the transaction hash as 32 raw bytes.
//
// Validation:
//   - signer must be non-nil; otherwise ErrNoSigner.
//   - len(verifiers) must equal len(signatures); the contract pairs them
//     positionally for its M-of-N attestation check.
//
// Conversion notes:
//   - JobID (string) is hashed via keccak256 to bytes32.
//   - Worker (NodeID, string) is parsed as a hex address via
//     common.HexToAddress. Invalid hex silently yields the zero address —
//     the contract will reject it, surfacing as ErrRevert at WaitMined.
//   - Similarity (float64 in 0..1) is encoded as uint16 bps (0..10000) with
//     out-of-range clamping.
//   - Severity (float64 in -1..1) is encoded as int16 signed bps
//     (-10000..10000).
func (p *AuditPoster) PostOutcome(
	ctx context.Context,
	outcome types.AuditOutcome,
	verifiers []types.NodeID,
	signatures [][]byte,
) ([]byte, error) {
	if p == nil {
		return nil, errors.New("eth: nil AuditPoster")
	}
	if p.signer == nil {
		return nil, ErrNoSigner
	}
	if len(verifiers) != len(signatures) {
		return nil, fmt.Errorf(
			"eth: verifier/signature length mismatch: %d verifiers, %d signatures",
			len(verifiers), len(signatures),
		)
	}
	if p.client == nil {
		return nil, fmt.Errorf("%w: nil client", ErrRPC)
	}

	jobID32 := jobIDToBytes32(outcome.JobID)
	workerAddr := common.HexToAddress(string(outcome.Worker))
	simBps := FloatToBps(outcome.Similarity)
	sevBps := FloatToSignedBps(outcome.Severity)

	verifierAddrs := make([]common.Address, len(verifiers))
	for i, v := range verifiers {
		verifierAddrs[i] = common.HexToAddress(string(v))
	}

	audBinding, err := p.client.Audit()
	if err != nil {
		return nil, fmt.Errorf("eth: bind audit: %w", err)
	}

	opts, err := p.signer.TransactOpts(ctx, p.client.RPC())
	if err != nil {
		return nil, fmt.Errorf("eth: build transact opts: %w", err)
	}

	tx, err := audBinding.PostOutcome(opts, jobID32, workerAddr, simBps, outcome.Pass, sevBps, verifierAddrs, signatures)
	if err != nil {
		// Drop the cached nonce so a subsequent retry refetches from chain.
		p.signer.invalidateNonce()
		return nil, fmt.Errorf("eth: postOutcome submit: %w", err)
	}

	if _, err := p.signer.WaitMined(ctx, p.client.RPC(), tx); err != nil {
		return nil, fmt.Errorf("eth: postOutcome wait: %w", err)
	}

	hash := tx.Hash()
	out := make([]byte, len(hash))
	copy(out, hash[:])
	return out, nil
}

// Compile-time assertion that AuditPoster satisfies the iface contract.
var _ iface.OnchainPoster = (*AuditPoster)(nil)
