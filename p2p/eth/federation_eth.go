// Package eth — federation_eth.go is the v1.0 Ethereum-backed implementation
// of iface.FederationEngine. It wraps a *Client (for read-side RPC + bound
// Federation contract) and an optional *Signer (for write-side tx submission)
// and translates every iface method into the corresponding Federation.sol
// call.
//
// Conventions
//
//   - NodeID is a string under iface; the contract expects common.Address. The
//     nodeIDToAddr helper does the conversion via common.HexToAddress, which
//     is tolerant of both "0x..." and bare-hex forms.
//   - PoolID is a string under iface; the contract uses bytes32. A pool ID
//     coming from the contract is rendered as "0x" + hex(bytes32). Going the
//     other way, a "0x"-prefixed 32-byte hex string is parsed as bytes32
//     directly; any other shape is keccak256-hashed so the round-trip is
//     stable for human-supplied names (see poolIDToBytes32).
//   - All read methods use bind.CallOpts{Context: ctx}; write methods route
//     through signer.TransactOpts and signer.WaitMined.
//   - The cache layer for read results lives one layer up (B5). This file is
//     pass-through.
//
// v1.0 limitations
//
//   - SetPoolEndorsement / RevokePoolEndorsement / RecordSettlement aren't in
//     Federation.sol yet; we keep them as local no-ops with a telemetry event
//     so callers can observe and v1.1 can fill them in.
//   - GetPool returns a minimal Pool (ID + Tax); the contract doesn't store
//     Members / Volume / TotalStake / Tier in v1.0.
//   - LeavePool's contract entry takes no node arg — msg.sender leaves. The
//     iface `node` parameter is informational; the signer must be that node.
//   - SetPerClientCredit's `client` arg likewise must match the signer.
package eth

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// FederationEngine routes iface.FederationEngine calls to Federation.sol.
//
// The event buffer (mu + events) is pointer-shared across WithContext clones
// so all derived engines append to a single drainable stream.
type FederationEngine struct {
	c   *Client
	s   *Signer
	ctx context.Context

	ev *eventBuf
}

// eventBuf is the engine's shared telemetry buffer. We split it out of the
// engine so WithContext can construct a fresh value type without copying a
// sync.Mutex.
type eventBuf struct {
	mu   sync.Mutex
	list []types.TelemetryEvent
}

// NewFederation constructs an adapter bound to the given client and signer.
// The signer is optional; without it, write methods return ErrNoSigner. The
// client is also nominally optional (some local-only stub methods don't touch
// the chain), but read/write methods require a non-nil client.
func NewFederation(c *Client, s *Signer) *FederationEngine {
	return &FederationEngine{c: c, s: s, ctx: context.Background(), ev: &eventBuf{}}
}

// WithContext returns a fresh engine carrying ctx. The event buffer is
// shared with the original; this is intentional (one engine, one drainable
// event stream regardless of which derived clone the call lands on).
func (f *FederationEngine) WithContext(ctx context.Context) *FederationEngine {
	if ctx == nil {
		ctx = context.Background()
	}
	return &FederationEngine{c: f.c, s: f.s, ctx: ctx, ev: f.ev}
}

// ----- helpers ---------------------------------------------------------------

func nodeIDToAddr(n types.NodeID) common.Address {
	return common.HexToAddress(string(n))
}

func addrToNodeID(a common.Address) types.NodeID {
	return types.NodeID(a.Hex())
}

// poolIDToBytes32 turns an iface PoolID into a bytes32. If the string is a
// "0x"-prefixed 66-character (32-byte) hex literal it's decoded verbatim;
// otherwise it's keccak256-hashed so human-readable pool names still produce
// a deterministic bytes32.
func poolIDToBytes32(p types.PoolID) [32]byte {
	s := string(p)
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		raw, err := hex.DecodeString(s[2:])
		if err == nil && len(raw) == 32 {
			var b [32]byte
			copy(b[:], raw)
			return b
		}
	}
	return crypto.Keccak256Hash([]byte(s))
}

// bytes32ToPoolID renders a contract-side bytes32 as the canonical iface
// PoolID — "0x" + 64 hex chars.
func bytes32ToPoolID(b [32]byte) types.PoolID {
	return types.PoolID("0x" + hex.EncodeToString(b[:]))
}

func isZeroBytes32(b [32]byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

// callOpts returns a CallOpts bound to the engine's context.
func (f *FederationEngine) callOpts() *bind.CallOpts {
	ctx := f.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return &bind.CallOpts{Context: ctx}
}

// transactOpts builds a *bind.TransactOpts using the configured signer.
func (f *FederationEngine) transactOpts() (*bind.TransactOpts, error) {
	if f.s == nil {
		return nil, ErrNoSigner
	}
	if f.c == nil {
		return nil, fmt.Errorf("%w: nil client", ErrRPC)
	}
	return f.s.TransactOpts(f.ctx, f.c.RPC())
}

// federation returns the bound Federation contract handle.
func (f *FederationEngine) federation() (*abigen.Federation, error) {
	if f.c == nil {
		return nil, fmt.Errorf("%w: nil client", ErrRPC)
	}
	return f.c.Federation()
}

// simulateCall encodes a Federation method's call data and runs it via
// eth_call against the bound contract address. Returns the raw return bytes.
// Used to fetch return values of write methods (e.g. RegisterPool's bytes32
// poolId, ConsumeCredit's bool) before submitting the actual transaction.
func (f *FederationEngine) simulateCall(method string, args ...interface{}) ([]byte, error) {
	if f.c == nil {
		return nil, fmt.Errorf("%w: nil client", ErrRPC)
	}
	parsed, err := abigen.FederationMetaData.GetAbi()
	if err != nil {
		return nil, fmt.Errorf("%w: parse abi: %v", ErrRPC, err)
	}
	data, err := parsed.Pack(method, args...)
	if err != nil {
		return nil, fmt.Errorf("eth: pack %s: %w", method, err)
	}
	from := common.Address{}
	if f.s != nil {
		from = f.s.Address()
	}
	to := f.c.Addresses().Federation
	msg := ethereum.CallMsg{From: from, To: &to, Data: data}
	out, err := f.c.RPC().CallContract(f.ctx, msg, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: eth_call %s: %v", ErrRPC, method, err)
	}
	return out, nil
}

// unpackBytes32 extracts the single bytes32 return value from raw ABI output.
func unpackBytes32(raw []byte) ([32]byte, error) {
	var out [32]byte
	if len(raw) < 32 {
		return out, fmt.Errorf("%w: short bytes32 return (%d)", ErrRPC, len(raw))
	}
	copy(out[:], raw[:32])
	return out, nil
}

// unpackBool extracts a single bool return (right-aligned in a 32-byte word).
func unpackBool(raw []byte) (bool, error) {
	if len(raw) < 32 {
		return false, fmt.Errorf("%w: short bool return (%d)", ErrRPC, len(raw))
	}
	// non-zero anywhere in the word == true; canonical ABI puts it in the
	// final byte.
	for _, b := range raw[:32] {
		if b != 0 {
			return true, nil
		}
	}
	return false, nil
}

// ----- Pool management -------------------------------------------------------

// RegisterPool submits a registerPool tx and returns the new pool's bytes32
// ID as an iface PoolID. The contract emits PoolRegistered(poolId, operator);
// we obtain the poolId via two redundant paths:
//
//  1. simulate-then-write: eth_call the same calldata against the latest
//     block to read the prospective return value. This makes the iface
//     contract synchronous even though the tx might mine later.
//  2. fallback: parse the receipt's PoolRegistered log via the abigen
//     filterer.
//
// If both fail we surface the underlying error.
func (f *FederationEngine) RegisterPool(operator types.NodeID, params iface.PoolParams) (types.PoolID, error) {
	if f.s == nil {
		return "", ErrNoSigner
	}
	fed, err := f.federation()
	if err != nil {
		return "", err
	}
	taxBps := FloatToBps(params.Tax)

	// (1) simulate to get the return value up front.
	var predicted [32]byte
	if raw, simErr := f.simulateCall("registerPool", taxBps, params.KYCRequired); simErr == nil {
		if b, uErr := unpackBytes32(raw); uErr == nil {
			predicted = b
		}
	}

	// (2) submit the real tx.
	opts, err := f.transactOpts()
	if err != nil {
		return "", err
	}
	tx, err := fed.RegisterPool(opts, taxBps, params.KYCRequired)
	if err != nil {
		f.s.invalidateNonce()
		return "", fmt.Errorf("%w: registerPool: %v", ErrRevert, err)
	}
	receipt, err := f.s.WaitMined(f.ctx, f.c.RPC(), tx)
	if err != nil {
		return "", err
	}
	// (3) fall back to log decoding if simulate path produced nothing.
	if isZeroBytes32(predicted) {
		filterer, fErr := abigen.NewFederationFilterer(f.c.Addresses().Federation, f.c.RPC())
		if fErr == nil {
			for _, lg := range receipt.Logs {
				if lg == nil {
					continue
				}
				ev, perr := filterer.ParsePoolRegistered(*lg)
				if perr == nil && ev != nil {
					predicted = ev.PoolId
					break
				}
			}
		}
	}
	if isZeroBytes32(predicted) {
		return "", fmt.Errorf("%w: registerPool returned no poolId", ErrRPC)
	}
	return bytes32ToPoolID(predicted), nil
}

// JoinPool calls Federation.joinPool(poolId). The `attestation` argument is
// unused in v1.0; callers can supply nil. Note that joinPool uses msg.sender
// as the joining node — the configured signer must be the same address as
// `node`. We don't enforce that here (the contract will revert if mismatched)
// to keep the call symmetric with the in-memory engine that does honor `node`.
func (f *FederationEngine) JoinPool(node types.NodeID, pool types.PoolID, attestation []byte) error {
	_ = attestation
	_ = node // informational; contract reads msg.sender
	if f.s == nil {
		return ErrNoSigner
	}
	fed, err := f.federation()
	if err != nil {
		return err
	}
	opts, err := f.transactOpts()
	if err != nil {
		return err
	}
	tx, err := fed.JoinPool(opts, poolIDToBytes32(pool))
	if err != nil {
		f.s.invalidateNonce()
		return fmt.Errorf("%w: joinPool: %v", ErrRevert, err)
	}
	if _, err := f.s.WaitMined(f.ctx, f.c.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// LeavePool calls Federation.leavePool(). The contract reads msg.sender; the
// `node` arg is informational and must equal the signer's address for the
// call to have its intended effect (the contract will revert otherwise).
func (f *FederationEngine) LeavePool(node types.NodeID) error {
	_ = node // informational; contract reads msg.sender
	if f.s == nil {
		return ErrNoSigner
	}
	fed, err := f.federation()
	if err != nil {
		return err
	}
	opts, err := f.transactOpts()
	if err != nil {
		return err
	}
	tx, err := fed.LeavePool(opts)
	if err != nil {
		f.s.invalidateNonce()
		return fmt.Errorf("%w: leavePool: %v", ErrRevert, err)
	}
	if _, err := f.s.WaitMined(f.ctx, f.c.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// GetPool returns a minimal Pool populated with what the v1.0 Federation
// contract knows: ID and Tax. Members, Volume, TotalStake, Tier, KYCRequired,
// and Operator are not on-chain in v1.0 and come back zero-valued.
func (f *FederationEngine) GetPool(pool types.PoolID) (types.Pool, error) {
	fed, err := f.federation()
	if err != nil {
		return types.Pool{}, err
	}
	b32 := poolIDToBytes32(pool)
	taxBps, err := fed.PoolTaxBps(f.callOpts(), b32)
	if err != nil {
		return types.Pool{}, fmt.Errorf("%w: poolTaxBps: %v", ErrRPC, err)
	}
	return types.Pool{
		ID:  pool,
		Tax: BpsToFloat(taxBps),
	}, nil
}

// PoolOf reads Federation.poolOf(node). The bool result is true iff the
// returned bytes32 is non-zero.
func (f *FederationEngine) PoolOf(node types.NodeID) (types.PoolID, bool) {
	fed, err := f.federation()
	if err != nil {
		return "", false
	}
	b32, err := fed.PoolOf(f.callOpts(), nodeIDToAddr(node))
	if err != nil || isZeroBytes32(b32) {
		return "", false
	}
	return bytes32ToPoolID(b32), true
}

// PoolTaxRate reads Federation.poolTaxBps and converts to a 0..1 float. Any
// RPC error collapses to 0 since the iface signature has no error channel.
func (f *FederationEngine) PoolTaxRate(pool types.PoolID) float64 {
	fed, err := f.federation()
	if err != nil {
		return 0
	}
	taxBps, err := fed.PoolTaxBps(f.callOpts(), poolIDToBytes32(pool))
	if err != nil {
		return 0
	}
	return BpsToFloat(taxBps)
}

// ----- Reputation ------------------------------------------------------------

// GetReputation reads Federation.reputations(node). EarnedScore and
// PoolEndorsement are int256 in the contract; we truncate to int64 (saturate
// on overflow) since types.Reputation uses int64. DonatedVerified is wei and
// is converted via WeiToGwFloor — any sub-gwei dust is discarded.
func (f *FederationEngine) GetReputation(node types.NodeID) (types.Reputation, error) {
	fed, err := f.federation()
	if err != nil {
		return types.Reputation{}, err
	}
	rep, err := fed.Reputations(f.callOpts(), nodeIDToAddr(node))
	if err != nil {
		return types.Reputation{}, fmt.Errorf("%w: reputations: %v", ErrRPC, err)
	}
	donated, _ := WeiToGwFloor(rep.DonatedVerified)
	return types.Reputation{
		NodeID:          node,
		EarnedScore:     truncateToInt64(rep.EarnedScore),
		DonatedVerified: donated,
		PoolEndorsement: truncateToInt64(rep.PoolEndorsement),
	}, nil
}

// truncateToInt64 clamps a *big.Int to the int64 range. Useful for int256
// reputation scores that, in practice, never come close to saturating but
// could in theory.
func truncateToInt64(v *big.Int) int64 {
	if v == nil {
		return 0
	}
	if v.IsInt64() {
		return v.Int64()
	}
	// saturate
	if v.Sign() > 0 {
		const maxInt64 = int64(^uint64(0) >> 1)
		return maxInt64
	}
	const minInt64 = -int64(^uint64(0)>>1) - 1
	return minInt64
}

// AddDonationCredit calls Federation.addDonationCredit(node, weiAmount).
func (f *FederationEngine) AddDonationCredit(node types.NodeID, verifiedValue types.Gwei) error {
	if f.s == nil {
		return ErrNoSigner
	}
	fed, err := f.federation()
	if err != nil {
		return err
	}
	opts, err := f.transactOpts()
	if err != nil {
		return err
	}
	tx, err := fed.AddDonationCredit(opts, nodeIDToAddr(node), GwToWei(verifiedValue))
	if err != nil {
		f.s.invalidateNonce()
		return fmt.Errorf("%w: addDonationCredit: %v", ErrRevert, err)
	}
	if _, err := f.s.WaitMined(f.ctx, f.c.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// OnAuditOutcome calls Federation.onAuditOutcome(jobId, worker, pass, severityBps).
// JobID is a string; we keccak it to bytes32 for the on-chain identifier
// (consistent with how iface.LedgerEngine packs jobIds).
func (f *FederationEngine) OnAuditOutcome(outcome types.AuditOutcome) error {
	if f.s == nil {
		return ErrNoSigner
	}
	fed, err := f.federation()
	if err != nil {
		return err
	}
	opts, err := f.transactOpts()
	if err != nil {
		return err
	}
	jobID := crypto.Keccak256Hash([]byte(string(outcome.JobID)))
	tx, err := fed.OnAuditOutcome(
		opts,
		jobID,
		nodeIDToAddr(outcome.Worker),
		outcome.Pass,
		FloatToSignedBps(outcome.Severity),
	)
	if err != nil {
		f.s.invalidateNonce()
		return fmt.Errorf("%w: onAuditOutcome: %v", ErrRevert, err)
	}
	if _, err := f.s.WaitMined(f.ctx, f.c.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// EffectiveReputationCap reads Federation.effectiveReputationCap(node). The
// int256 result truncates to int64 (saturate on overflow). Returns 0 on RPC
// error since the iface has no error channel.
func (f *FederationEngine) EffectiveReputationCap(node types.NodeID) int64 {
	fed, err := f.federation()
	if err != nil {
		return 0
	}
	v, err := fed.EffectiveReputationCap(f.callOpts(), nodeIDToAddr(node))
	if err != nil {
		return 0
	}
	return truncateToInt64(v)
}

// ----- Pool endorsement (v1.0 stub) ------------------------------------------

// ErrUnimplementedV1 marks v1.0 stubs that have no Federation.sol backing yet.
var ErrUnimplementedV1 = errors.New("eth: method not implemented in Federation.sol v1.0 (local stub only)")

// SetPoolEndorsement is a no-op in v1.0: Federation.sol doesn't expose a
// setPoolEndorsement entry yet. We emit a telemetry event so the orchestrator
// can observe intent and a v1.1 migration can replay the buffer.
func (f *FederationEngine) SetPoolEndorsement(pool types.PoolID, node types.NodeID, amount int64) error {
	return f.EmitEvent(types.TelemetryEvent{
		Kind: "pool_endorsement_set_pending",
		Payload: map[string]any{
			"pool":   string(pool),
			"node":   string(node),
			"amount": amount,
			"note":   "v1.0 stub — no on-chain effect",
		},
	})
}

// RevokePoolEndorsement is the inverse of SetPoolEndorsement; same v1.0 stub.
func (f *FederationEngine) RevokePoolEndorsement(node types.NodeID) error {
	return f.EmitEvent(types.TelemetryEvent{
		Kind: "pool_endorsement_revoke_pending",
		Payload: map[string]any{
			"node": string(node),
			"note": "v1.0 stub — no on-chain effect",
		},
	})
}

// RecordSettlement is a no-op in v1.0: pool volume isn't tracked on-chain.
// Emits telemetry so downstream tier-calculators can observe the stream.
func (f *FederationEngine) RecordSettlement(pool types.PoolID, value types.Gwei) error {
	return f.EmitEvent(types.TelemetryEvent{
		Kind: "settlement_recorded",
		Payload: map[string]any{
			"pool":  string(pool),
			"value": int64(value),
		},
	})
}

// ----- Telemetry -------------------------------------------------------------

// EmitEvent appends to the in-memory ring. The buffer is unbounded; callers
// are expected to DrainEvents periodically.
func (f *FederationEngine) EmitEvent(event types.TelemetryEvent) error {
	if f.ev == nil {
		// Defensive: engines constructed via struct literals rather than
		// NewFederation get a lazy buffer on first emit. Not concurrency-safe
		// in that one race window, but real callers go through NewFederation.
		f.ev = &eventBuf{}
	}
	f.ev.mu.Lock()
	defer f.ev.mu.Unlock()
	f.ev.list = append(f.ev.list, event)
	return nil
}

// DrainEvents returns and clears the buffered events. Safe under concurrent
// EmitEvent calls.
func (f *FederationEngine) DrainEvents() []types.TelemetryEvent {
	if f.ev == nil {
		return nil
	}
	f.ev.mu.Lock()
	defer f.ev.mu.Unlock()
	out := f.ev.list
	f.ev.list = nil
	return out
}

// ----- Credit-line methods (v1.0) --------------------------------------------

// ErrClientMismatch is returned when iface.SetPerClientCredit is called with
// a `client` arg that doesn't equal the configured signer's address. The
// underlying contract reads msg.sender, so the engine can only honor calls
// where the signer IS the client.
var ErrClientMismatch = errors.New("eth: SetPerClientCredit client arg must match signer address")

// SetPerClientCredit calls Federation.setPerClientCredit(perNodeMaxWei,
// totalExposureWei). The contract uses msg.sender as the client; we reject
// the call if `client` doesn't match the signer.
func (f *FederationEngine) SetPerClientCredit(client types.NodeID, perNodeMax types.Gwei, totalExposure types.Gwei) error {
	if f.s == nil {
		return ErrNoSigner
	}
	if nodeIDToAddr(client) != f.s.Address() {
		return fmt.Errorf("%w: client=%s signer=%s",
			ErrClientMismatch, nodeIDToAddr(client).Hex(), f.s.Address().Hex())
	}
	fed, err := f.federation()
	if err != nil {
		return err
	}
	opts, err := f.transactOpts()
	if err != nil {
		return err
	}
	tx, err := fed.SetPerClientCredit(opts, GwToWei(perNodeMax), GwToWei(totalExposure))
	if err != nil {
		f.s.invalidateNonce()
		return fmt.Errorf("%w: setPerClientCredit: %v", ErrRevert, err)
	}
	if _, err := f.s.WaitMined(f.ctx, f.c.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// ConsumeCredit calls Federation.consumeCredit(creditor, debtor, weiAmount).
// The contract returns bool: true if credit was extended, false if it
// declined (over per-node cap or total exposure). We learn that return value
// via a pre-submit eth_call simulation; if the simulation says ok=false we
// don't bother submitting the tx (declining isn't an error, just a no-op).
func (f *FederationEngine) ConsumeCredit(creditor, debtor types.NodeID, amount types.Gwei) (bool, error) {
	if f.s == nil {
		return false, ErrNoSigner
	}
	fed, err := f.federation()
	if err != nil {
		return false, err
	}
	weiAmount := GwToWei(amount)
	creditorAddr := nodeIDToAddr(creditor)
	debtorAddr := nodeIDToAddr(debtor)

	// simulate first to learn the return value
	raw, simErr := f.simulateCall("consumeCredit", creditorAddr, debtorAddr, weiAmount)
	if simErr != nil {
		return false, simErr
	}
	ok, uErr := unpackBool(raw)
	if uErr != nil {
		return false, uErr
	}
	if !ok {
		// credit declined; don't waste gas on a no-op write.
		return false, nil
	}

	opts, err := f.transactOpts()
	if err != nil {
		return false, err
	}
	tx, err := fed.ConsumeCredit(opts, creditorAddr, debtorAddr, weiAmount)
	if err != nil {
		f.s.invalidateNonce()
		return false, fmt.Errorf("%w: consumeCredit: %v", ErrRevert, err)
	}
	if _, err := f.s.WaitMined(f.ctx, f.c.RPC(), tx); err != nil {
		return false, err
	}
	return true, nil
}

// RepayCredit calls Federation.repayCredit(creditor, debtor, weiAmount).
// Overpayment reverts on-chain and surfaces here as ErrRevert.
func (f *FederationEngine) RepayCredit(creditor, debtor types.NodeID, amount types.Gwei) error {
	if f.s == nil {
		return ErrNoSigner
	}
	fed, err := f.federation()
	if err != nil {
		return err
	}
	opts, err := f.transactOpts()
	if err != nil {
		return err
	}
	tx, err := fed.RepayCredit(opts, nodeIDToAddr(creditor), nodeIDToAddr(debtor), GwToWei(amount))
	if err != nil {
		f.s.invalidateNonce()
		return fmt.Errorf("%w: repayCredit: %v", ErrRevert, err)
	}
	if _, err := f.s.WaitMined(f.ctx, f.c.RPC(), tx); err != nil {
		return err
	}
	return nil
}

// OutstandingDebt reads Federation.debtWei(creditor, debtor). Converts wei →
// gwei via WeiToGwFloor (sub-gwei dust is unrepresentable in types.Gwei).
func (f *FederationEngine) OutstandingDebt(creditor, debtor types.NodeID) (types.Gwei, error) {
	fed, err := f.federation()
	if err != nil {
		return 0, err
	}
	wei, err := fed.DebtWei(f.callOpts(), nodeIDToAddr(creditor), nodeIDToAddr(debtor))
	if err != nil {
		return 0, fmt.Errorf("%w: debtWei: %v", ErrRPC, err)
	}
	gw, gErr := WeiToGwFloor(wei)
	if gErr != nil {
		return 0, gErr
	}
	return gw, nil
}

// ----- interface assertion ---------------------------------------------------

var _ iface.FederationEngine = (*FederationEngine)(nil)
