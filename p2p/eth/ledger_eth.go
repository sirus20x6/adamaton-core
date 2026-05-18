package eth

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// jobIDToBytes32 is defined in audit_eth.go — the two callers (audit
// outcome posting and ledger lock/release) must produce identical bytes32
// values for the same JobID string or escrow won't match the audit.

// LedgerEngine is the on-chain implementation of iface.LedgerEngine. Every
// method routes to the corresponding Ledger.sol entry-point via the abigen
// bindings.
//
// The engine deliberately does no caching at this layer — the iface methods
// for NetworkTaxRate() and InsuranceReserve() call the chain on every
// invocation. A cache layer is planned (see B5) and will wrap this engine.
//
// Context handling: iface.LedgerEngine methods do not take a context.Context.
// Callers that need per-call cancellation or deadlines should obtain a
// scoped engine via WithContext(ctx). The default engine uses
// context.Background(), which is appropriate for the orchestrator's
// long-running goroutine model.
//
// NodeID conversion: types.NodeID is a string but Ledger.sol expects
// common.Address. Node IDs that don't parse as a 20-byte hex address resolve
// to the zero address, which the contract rejects via a revert. Callers
// should pre-validate IDs they construct themselves; for IDs that arrived
// over the wire the revert path is the safety net.
//
// JobID conversion: types.JobID is a string but Ledger.sol uses bytes32. We
// derive the on-chain identifier as keccak256(jobID). The mapping is
// deterministic and identical for any caller that observes the same string.
type LedgerEngine struct {
	client *Client
	signer *Signer // may be nil for read-only mode
	ctx    context.Context
}

// NewLedger constructs a LedgerEngine. The Client is required; the Signer is
// optional and may be nil to obtain a read-only engine (write methods then
// return ErrNoSigner). The engine's default context is context.Background();
// use WithContext to scope a fresh engine to a different ctx.
func NewLedger(c *Client, s *Signer) *LedgerEngine {
	return &LedgerEngine{
		client: c,
		signer: s,
		ctx:    context.Background(),
	}
}

// WithContext returns a shallow copy of the engine that uses ctx for the
// underlying chain calls. The receiver is unchanged. This is the iface-safe
// way to thread a per-operation context through a context-less interface.
func (e *LedgerEngine) WithContext(ctx context.Context) *LedgerEngine {
	cp := *e
	cp.ctx = ctx
	return &cp
}

// nodeIDToAddress converts a NodeID string to a common.Address. An unparseable
// ID yields the zero address (the chain then reverts on the call).
func nodeIDToAddress(n types.NodeID) common.Address {
	return common.HexToAddress(string(n))
}

// reasonToHash converts an arbitrary reason string to the bytes32 reasonHash
// the contract logs against a reserve payout.
func reasonToHash(reason string) [32]byte {
	var out [32]byte
	h := crypto.Keccak256Hash([]byte(reason))
	copy(out[:], h[:32])
	return out
}

// callOpts builds a read-side CallOpts bound to the engine's context.
func (e *LedgerEngine) callOpts() *bind.CallOpts {
	return &bind.CallOpts{Context: e.ctx}
}

// writeOpts builds a write-side TransactOpts. Returns ErrNoSigner when the
// engine was constructed without a signer.
func (e *LedgerEngine) writeOpts() (*bind.TransactOpts, error) {
	if e.signer == nil {
		return nil, ErrNoSigner
	}
	return e.signer.TransactOpts(e.ctx, e.client.RPC())
}

// ledger retrieves the cached Ledger binding from the Client.
func (e *LedgerEngine) ledger() (*abigen.Ledger, error) {
	return e.client.Ledger()
}

// --- iface.LedgerEngine: stake management ---------------------------------

// DepositStake deposits `amount` gwei (converted to wei via opts.Value) of
// the caller's stake. The contract attributes the deposit to msg.sender —
// the signer the engine is constructed with — so there is no explicit node
// argument at this surface.
func (e *LedgerEngine) DepositStake(amount types.Gwei) error {
	led, err := e.ledger()
	if err != nil {
		return err
	}
	opts, err := e.writeOpts()
	if err != nil {
		return err
	}
	opts.Value = GwToWei(amount)
	tx, err := led.DepositStake(opts)
	if err != nil {
		if e.signer != nil {
			e.signer.invalidateNonce()
		}
		return fmt.Errorf("%w: depositStake: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// WithdrawStake withdraws `amount` gwei from the caller's available stake.
// The contract identifies the caller by msg.sender (the engine's bound
// signer); no explicit node argument.
func (e *LedgerEngine) WithdrawStake(amount types.Gwei) error {
	led, err := e.ledger()
	if err != nil {
		return err
	}
	opts, err := e.writeOpts()
	if err != nil {
		return err
	}
	tx, err := led.WithdrawStake(opts, GwToWei(amount))
	if err != nil {
		if e.signer != nil {
			e.signer.invalidateNonce()
		}
		return fmt.Errorf("%w: withdrawStake: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// GetStake returns the on-chain stake for `node`. The contract returns
// (available, lockedTotal) — it does not break down locked by job. The
// returned Stake.Locked is an empty map; callers that need per-job
// breakdowns must query the event log (StakeLocked events).
func (e *LedgerEngine) GetStake(node types.NodeID) (types.Stake, error) {
	led, err := e.ledger()
	if err != nil {
		return types.Stake{}, err
	}
	res, err := led.GetStake(e.callOpts(), nodeIDToAddress(node))
	if err != nil {
		return types.Stake{}, fmt.Errorf("%w: getStake: %v", ErrRPC, err)
	}
	avail, err := WeiToGw(res.Available)
	if err != nil {
		return types.Stake{}, fmt.Errorf("getStake.available: %w", err)
	}
	// LockedTotal is the aggregate; iface uses a per-job map. We return an
	// empty map here — per-job breakdowns require event log scanning, which
	// belongs to events.go, not the pure ledger pass-through.
	_ = res.LockedTotal
	return types.Stake{
		NodeID:    node,
		Available: avail,
		Locked:    map[types.JobID]types.Gwei{},
	}, nil
}

// --- iface.LedgerEngine: per-job escrow -----------------------------------

// LockForJob escrows both legs of the trade for jobID: stake from worker's
// available balance, gross from publisher's available balance. Both must have
// enough available stake or the contract reverts via InsufficientStake.
// Submitting the same jobID twice reverts via JobIdReused.
func (e *LedgerEngine) LockForJob(worker, publisher types.NodeID, jobID types.JobID, stake, gross types.Gwei) error {
	led, err := e.ledger()
	if err != nil {
		return err
	}
	opts, err := e.writeOpts()
	if err != nil {
		return err
	}
	tx, err := led.LockForJob(
		opts,
		nodeIDToAddress(worker),
		nodeIDToAddress(publisher),
		jobIDToBytes32(jobID),
		GwToWei(stake),
		GwToWei(gross),
	)
	if err != nil {
		if e.signer != nil {
			e.signer.invalidateNonce()
		}
		return fmt.Errorf("%w: lockForJob: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// ReleaseFromJob releases the escrow on `jobID` with `slashFraction` (0..1)
// of the locked amount diverted to the insurance reserve and the remainder
// returned to the staker. Returns (slashed, returned) in gwei.
//
// abigen's generated write method returns only (*types.Transaction, error)
// — the contract's own (slashed, returned) return values are not exposed
// through that path. To surface them we run a read-only simulation via
// eth_call (LedgerRaw.Call) with the same arguments immediately before
// submitting the write, decode the (uint256,uint256) outputs, then submit
// the state-mutating transaction. The simulation and the real call see the
// same chain state because both happen within the same block tip we're
// signing against; a reorg between them would re-simulate on retry.
func (e *LedgerEngine) ReleaseFromJob(jobID types.JobID, slashFraction float64) (types.Gwei, types.Gwei, error) {
	led, err := e.ledger()
	if err != nil {
		return 0, 0, err
	}
	if e.signer == nil {
		return 0, 0, ErrNoSigner
	}
	bps := FloatToBps(slashFraction)
	jid := jobIDToBytes32(jobID)

	// Simulate to capture (slashed, returned).
	var out []interface{}
	raw := abigen.LedgerRaw{Contract: led}
	if err := raw.Call(e.callOpts(), &out, "releaseFromJob", jid, bps); err != nil {
		return 0, 0, fmt.Errorf("%w: releaseFromJob simulate: %v", ErrRPC, err)
	}
	if len(out) < 2 {
		return 0, 0, fmt.Errorf("%w: releaseFromJob simulate: short return", ErrRPC)
	}
	slashedWei, ok1 := out[0].(*big.Int)
	returnedWei, ok2 := out[1].(*big.Int)
	if !ok1 || !ok2 {
		return 0, 0, fmt.Errorf("%w: releaseFromJob simulate: bad return types", ErrRPC)
	}

	// Submit the real transaction.
	opts, err := e.writeOpts()
	if err != nil {
		return 0, 0, err
	}
	tx, err := led.ReleaseFromJob(opts, jid, bps)
	if err != nil {
		e.signer.invalidateNonce()
		return 0, 0, fmt.Errorf("%w: releaseFromJob: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return 0, 0, err
	}

	slashed, err := WeiToGw(slashedWei)
	if err != nil {
		return 0, 0, fmt.Errorf("releaseFromJob.slashed: %w", err)
	}
	returned, err := WeiToGw(returnedWei)
	if err != nil {
		return 0, 0, fmt.Errorf("releaseFromJob.returned: %w", err)
	}
	return slashed, returned, nil
}

// --- v1.2 admin force-release ---------------------------------------------

// AdminReleaseFromJob force-unwinds a stranded on-chain lock without
// slashing or settling. Both parties (worker and publisher) get their
// full deposits refunded to their available balances. Intended for
// locks the orchestrator created and then abandoned before any audit
// outcome posted on chain (provider error, audit-machinery error —
// see p2p/orchestrator.releaseLockOnError under DeferSettlement).
//
// Caller must be DEFAULT_ADMIN_ROLE on the on-chain Ledger contract.
// `reason` is a short ASCII tag (e.g. "provider_error", "audit_error",
// "manual_recovery") that is keccak256-hashed and emitted in the
// LockAdminReleased event for audit-trail purposes; the contract does
// NOT interpret it.
//
// Does NOT simulate first — there's no return value to capture, just a
// state mutation. We submit directly and surface revert reasons through
// the wait-mined path.
func (e *LedgerEngine) AdminReleaseFromJob(jobID types.JobID, reason string) error {
	led, err := e.ledger()
	if err != nil {
		return err
	}
	if e.signer == nil {
		return ErrNoSigner
	}
	jid := jobIDToBytes32(jobID)
	reasonHash := reasonToHash(reason)

	opts, err := e.writeOpts()
	if err != nil {
		return err
	}
	tx, err := led.AdminReleaseFromJob(opts, jid, reasonHash)
	if err != nil {
		e.signer.invalidateNonce()
		return fmt.Errorf("%w: adminReleaseFromJob: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// --- iface.LedgerEngine: settlement ---------------------------------------

// SettleJob is the clean-path consumer of the lock record. The contract
// reads (worker, publisher, stake, gross) from the LockRec written at
// LockForJob time; only poolTaxRate is needed at this layer. The contract
// already knows its own networkTaxBps. Returns the worker's net wei paid.
//
// Like ReleaseFromJob, the abigen-generated write returns only the
// transaction handle, not the paidWei value, so we simulate via eth_call to
// capture paidWei before submitting the real settlement.
func (e *LedgerEngine) SettleJob(jobID types.JobID, poolTaxRate float64) (types.Gwei, error) {
	led, err := e.ledger()
	if err != nil {
		return 0, err
	}
	if e.signer == nil {
		return 0, ErrNoSigner
	}
	jid := jobIDToBytes32(jobID)
	poolBps := FloatToBps(poolTaxRate)

	// Simulate to capture paidWei.
	var out []interface{}
	raw := abigen.LedgerRaw{Contract: led}
	if err := raw.Call(e.callOpts(), &out, "settleJob", jid, poolBps); err != nil {
		return 0, fmt.Errorf("%w: settleJob simulate: %v", ErrRPC, err)
	}
	if len(out) < 1 {
		return 0, fmt.Errorf("%w: settleJob simulate: short return", ErrRPC)
	}
	paidWei, ok := out[0].(*big.Int)
	if !ok {
		return 0, fmt.Errorf("%w: settleJob simulate: bad return type", ErrRPC)
	}

	// Submit the real transaction.
	opts, err := e.writeOpts()
	if err != nil {
		return 0, err
	}
	tx, err := led.SettleJob(opts, jid, poolBps)
	if err != nil {
		e.signer.invalidateNonce()
		return 0, fmt.Errorf("%w: settleJob: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return 0, err
	}

	paid, err := WeiToGw(paidWei)
	if err != nil {
		return 0, fmt.Errorf("settleJob.paid: %w", err)
	}
	return paid, nil
}

// --- iface.LedgerEngine: network tax accounting ---------------------------

// NetworkTaxRate returns the current network tax rate in the float 0..1
// range. The contract stores it as basis points; we convert on read. No
// cache here — a cache layer is planned (B5) and will wrap this engine.
//
// v1.0 tightening: the iface now returns an error so chain-RPC failures
// surface to the caller. An orchestrator that silently received 0.0 here
// would settle jobs under-taxed against the publisher's expectation.
func (e *LedgerEngine) NetworkTaxRate() (float64, error) {
	led, err := e.ledger()
	if err != nil {
		return 0, err
	}
	bps, err := led.NetworkTaxBps(e.callOpts())
	if err != nil {
		return 0, fmt.Errorf("%w: networkTaxBps: %v", ErrRPC, err)
	}
	return BpsToFloat(bps), nil
}

// UpdateNetworkTaxRate updates the network tax rate to newRate (0..1).
// Restricted on-chain to the governance role; non-authorized signers see a
// revert at WaitMined.
func (e *LedgerEngine) UpdateNetworkTaxRate(newRate float64) error {
	led, err := e.ledger()
	if err != nil {
		return err
	}
	opts, err := e.writeOpts()
	if err != nil {
		return err
	}
	tx, err := led.UpdateNetworkTaxBps(opts, FloatToBps(newRate))
	if err != nil {
		if e.signer != nil {
			e.signer.invalidateNonce()
		}
		return fmt.Errorf("%w: updateNetworkTaxBps: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// --- iface.LedgerEngine: insurance reserve --------------------------------

// InsuranceReserve returns the current insurance reserve in gwei. The chain
// holds wei; we floor-convert on read (the reserve is always an integer
// number of gwei in practice, but a defensive floor prevents spurious
// ErrPrecisionLoss on the read path).
//
// v1.0 tightening: the iface now returns an error so chain-RPC failures
// surface to the caller. An orchestrator that silently received 0 here
// would interpret it as "reserve drained" and could trigger a tax-bump.
func (e *LedgerEngine) InsuranceReserve() (types.Gwei, error) {
	led, err := e.ledger()
	if err != nil {
		return 0, err
	}
	wei, err := led.InsuranceReserveWei(e.callOpts())
	if err != nil {
		return 0, fmt.Errorf("%w: insuranceReserveWei: %v", ErrRPC, err)
	}
	g, err := WeiToGwFloor(wei)
	if err != nil {
		return 0, fmt.Errorf("insuranceReserve: %w", err)
	}
	return g, nil
}

// PayoutFromReserve pays `amount` gwei from the insurance reserve to `to`,
// tagged on-chain with keccak256(reason) for off-chain reconciliation.
func (e *LedgerEngine) PayoutFromReserve(to types.NodeID, amount types.Gwei, reason string) error {
	led, err := e.ledger()
	if err != nil {
		return err
	}
	opts, err := e.writeOpts()
	if err != nil {
		return err
	}
	tx, err := led.PayoutFromReserve(opts, nodeIDToAddress(to), GwToWei(amount), reasonToHash(reason))
	if err != nil {
		if e.signer != nil {
			e.signer.invalidateNonce()
		}
		return fmt.Errorf("%w: payoutFromReserve: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// --- iface.LedgerEngine: Phase 8.2 stealth commit -----------------------

// CommitStealth pre-registers a stealth recipient for `jobID`. The
// orchestrator calls this between LockForJob and the dispute window
// closing; the eventual SettleJob will transparently route payment
// through the stealth path. stealthAddress is the 20-byte EOA;
// ephemeralPubKey is 33-byte compressed secp256k1; metadata's first
// byte is the view tag for scheme 0x01.
func (e *LedgerEngine) CommitStealth(jobID types.JobID, stealthAddress []byte, schemeID uint8, ephemeralPubKey, metadata []byte) error {
	led, err := e.ledger()
	if err != nil {
		return err
	}
	opts, err := e.writeOpts()
	if err != nil {
		return err
	}
	if len(stealthAddress) != 20 {
		return fmt.Errorf("eth: CommitStealth: stealthAddress must be 20 bytes, got %d", len(stealthAddress))
	}
	var addr common.Address
	copy(addr[:], stealthAddress)
	tx, err := led.CommitStealth(
		opts,
		jobIDToBytes32(jobID),
		addr,
		new(big.Int).SetUint64(uint64(schemeID)),
		ephemeralPubKey,
		metadata,
	)
	if err != nil {
		if e.signer != nil {
			e.signer.invalidateNonce()
		}
		return fmt.Errorf("%w: commitStealth: %v", ErrRPC, err)
	}
	if _, err := e.signer.WaitMined(e.ctx, e.client.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// Static assertion: LedgerEngine satisfies iface.LedgerEngine.
var _ iface.LedgerEngine = (*LedgerEngine)(nil)
