package eth

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sync"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
	"github.com/sirus20x6/adamaton-core/p2p/iface"
)

// ReputationVerifierEngine wraps an on-chain IReputationVerifier
// implementation (the real Groth16 verifier OR the
// MockReputationVerifier from contracts/src/MockReputationVerifier.sol).
// Construct with NewReputationVerifier; the engine is stateless
// after construction.
type ReputationVerifierEngine struct {
	client *Client
	addr   common.Address
	ctx    context.Context

	// Cached binding — abigen.NewReputationVerifier is cheap but
	// not free; reuse the same instance per Engine.
	mu      mutexHandle
	binding *abigen.ReputationVerifier
}

// mutexHandle hides the lock fields so the godoc on the public
// type stays focused on the API surface.
type mutexHandle struct {
	rw sync.RWMutex
}

// NewReputationVerifier binds a ReputationVerifierEngine to the
// contract at `addr`. The contract MUST implement
// IReputationVerifier (the on-chain Solidity interface) — both
// the real Groth16 verifier and the MockReputationVerifier
// satisfy this.
func NewReputationVerifier(client *Client, addr common.Address) (*ReputationVerifierEngine, error) {
	if client == nil {
		return nil, errors.New("eth: ReputationVerifier requires non-nil client")
	}
	if addr == (common.Address{}) {
		return nil, errors.New("eth: ReputationVerifier requires non-zero address")
	}
	return &ReputationVerifierEngine{
		client: client,
		addr:   addr,
		ctx:    context.Background(),
	}, nil
}

// WithContext returns a shallow copy bound to ctx. Used by the
// orchestrator to plumb cancellation through to the contract
// calls.
func (e *ReputationVerifierEngine) WithContext(ctx context.Context) *ReputationVerifierEngine {
	if ctx == nil {
		ctx = context.Background()
	}
	out := *e
	out.ctx = ctx
	return &out
}

func (e *ReputationVerifierEngine) bind() (*abigen.ReputationVerifier, error) {
	e.mu.rw.RLock()
	if e.binding != nil {
		b := e.binding
		e.mu.rw.RUnlock()
		return b, nil
	}
	e.mu.rw.RUnlock()
	e.mu.rw.Lock()
	defer e.mu.rw.Unlock()
	if e.binding != nil {
		return e.binding, nil
	}
	b, err := abigen.NewReputationVerifier(e.addr, e.client.RPC())
	if err != nil {
		return nil, fmt.Errorf("eth: bind ReputationVerifier: %w", err)
	}
	e.binding = b
	return b, nil
}

// Verify calls IReputationVerifier.verify on-chain (a view call —
// no gas, no signer needed). Returns nil on a true result and a
// descriptive error on false-or-revert. Mirrors the on-chain
// interface signature exactly (see contracts/src/interfaces/
// IReputationVerifier.sol).
func (e *ReputationVerifierEngine) Verify(
	proof []byte,
	accumulatorRoot [32]byte,
	minAuditedPasses uint8,
	maxSeverityBps uint16,
	contextHash [32]byte,
	nullifierHash [32]byte,
) error {
	b, err := e.bind()
	if err != nil {
		return err
	}
	ok, err := b.Verify(
		&bind.CallOpts{Context: e.ctx},
		proof,
		accumulatorRoot,
		minAuditedPasses,
		maxSeverityBps,
		contextHash,
		nullifierHash,
	)
	if err != nil {
		// The real Groth16 verifier reverts on invalid proofs (the
		// pairing-check precompile reverts inside the verifier
		// loop). Surface the revert verbatim so operators can tell
		// "RPC went away" from "proof was bad" in the orchestrator
		// log.
		return fmt.Errorf("eth: ReputationVerifier.verify: %w", err)
	}
	if !ok {
		return errors.New("eth: ReputationVerifier.verify: returned false (proof rejected)")
	}
	return nil
}

// VerificationKeyHash returns the deployed contract's VK
// fingerprint. Workers + orchestrators pin against this to detect
// verifier-contract swaps.
func (e *ReputationVerifierEngine) VerificationKeyHash() ([32]byte, error) {
	b, err := e.bind()
	if err != nil {
		return [32]byte{}, err
	}
	h, err := b.VerificationKeyHash(&bind.CallOpts{Context: e.ctx})
	if err != nil {
		return [32]byte{}, fmt.Errorf("eth: ReputationVerifier.verificationKeyHash: %w", err)
	}
	return h, nil
}

// Address returns the contract address this engine is bound to.
// Useful for log lines + pinning.
func (e *ReputationVerifierEngine) Address() common.Address { return e.addr }

// Static assertion that the engine satisfies the iface contract.
var _ iface.ReputationVerifier = (*ReputationVerifierEngine)(nil)

// Unused import guard — keeps the math/big import alive in case
// future predicates land here.
var _ = big.NewInt
