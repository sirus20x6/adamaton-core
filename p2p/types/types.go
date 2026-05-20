// Package types defines shared types for the P2P compute network. See docs/p2p-plan/01-contracts.md for the canonical contract.
package types

import "time"

// Money is the internal unit of account: micro-USDC (1e-6 USDC).
// 1 USDC == 1_000_000 Money. int64 holds up to ~9.2 trillion USDC.
//
// v1.0 also exposes the same underlying type as Gwei (10⁻⁹ ETH); see the
// Gwei alias below. Part B will replace Money with Gwei wholesale in a
// later commit; until then, both names refer to the same int64 quantum
// of value and the constants below give whichever magnitude you want.
type Money int64

const (
	MicroUSDC Money = 1
	MilliUSDC Money = 1_000
	USDC      Money = 1_000_000
)

// Gwei is the v1.0 protocol's native unit: 10⁻⁹ ETH. Aliased to Money
// during the v0→v1 transition; Part B's adapter relabels this in place
// once the contracts land. Until then, callers may use either name —
// they are the same type.
type Gwei = Money

const (
	Gwei1    Gwei = 1
	MilliETH Gwei = 1_000_000     // 0.001 ETH = 10⁶ gwei
	ETH      Gwei = 1_000_000_000 // 1 ETH    = 10⁹ gwei
)

type NodeID string
type PoolID string
type JobID string
type AuditID string

type JobCategory string

const (
	JobEmbedding            JobCategory = "embedding"
	JobRerank               JobCategory = "rerank"
	JobIdentityRegistration JobCategory = "identity-registration"
)

type Precision string

const (
	PrecisionFP32 Precision = "fp32"
	PrecisionFP16 Precision = "fp16"
	PrecisionINT8 Precision = "int8"
)

type Job struct {
	ID        JobID
	Category  JobCategory
	Model     string    // e.g. "BGE-M3"
	Precision Precision // declared by the worker upon acceptance
	Payload   []byte    // serialized input
	Value     Money     // gross price the publisher pays (pre-tax)
	OfferedAt time.Time
	Publisher NodeID
	Worker    NodeID // set on acceptance

	// StealthMetaAddress (Phase 8.2) is the recipient worker's ERC-5564
	// stealth meta-address — raw 66 bytes: compressed(S) || compressed(V),
	// OR the "st:eth:0x<132-hex>" / "0x<132-hex>" string form. When
	// non-empty AND OrchestratorConfig.StealthMode is true, the
	// orchestrator derives a one-time stealth address per job and
	// commits it to the on-chain ledger so the eventual settlement
	// routes payment through the stealth path. nil/empty = use the
	// worker's EOA (v1.0 behaviour, default).
	StealthMetaAddress []byte

	// ZKReputationProof + the four ZKReputationPublic* fields below
	// (Phase 8.3) carry the worker's Groth16 proof of reputation
	// predicate satisfaction. When non-empty AND
	// OrchestratorConfig.ZKReputationMode is true, the orchestrator's
	// rep-check step skips Federation.EffectiveReputationCap entirely
	// and instead calls the configured ReputationVerifier.Verify
	// against these inputs. The publisher learns ONLY that the worker
	// satisfies the predicate; the specific audit history that
	// qualifies them is hidden.
	//
	// Generation lives in adamaton-wallet (Phase 8.3 PR 5);
	// verification lives in contracts/src/{Mock,}ReputationVerifier.sol.
	// See contracts/docs/ADR-003-zk-reputation.md.
	ZKReputationProof []byte

	// ZKReputationAccumulatorRoot is the Audit contract's global
	// accumulatorRoot() at proving time. The orchestrator MUST
	// cross-check this against the live chain value before calling
	// Verify — a stale root would let a worker prove against an
	// out-of-date audit set. (Revised 2026-05-19: was
	// ZKReputationCommitmentRoot under the per-worker-tree model,
	// now the global audit accumulator root.)
	ZKReputationAccumulatorRoot [32]byte

	// ZKReputationMinPasses is the predicate's count threshold:
	// "I have at least this many passing audits committed in the
	// accumulator".
	ZKReputationMinPasses uint8

	// ZKReputationMaxSeverityBps is the predicate's aggregate
	// severity ceiling. Sum of included leaves' severityBps must
	// be ≤ this value.
	ZKReputationMaxSeverityBps uint16

	// ZKReputationContextHash binds the proof to a specific consumer
	// (typically keccak256(jobId, expirationBlock, verifierAddress)).
	// Caller computes this; the worker's prover embeds the same
	// value; the verifier rejects on mismatch. Prevents proof replay
	// across jobs.
	ZKReputationContextHash [32]byte

	// ZKReputationNullifierHash is Poseidon(idSecret, contextHash),
	// published so the verifier contract can record + reject a
	// repeat. Prevents a worker reusing one proof for the same
	// job. (Added 2026-05-19 with the Semaphore-nullifier circuit
	// revision.)
	ZKReputationNullifierHash [32]byte
}

type JobReceipt struct {
	JobID  JobID
	Worker NodeID
	Output []byte // serialized output (cosine vector or rerank scores)
	DoneAt time.Time
}

type Stake struct {
	NodeID    NodeID
	Available Money           // free, withdrawable
	Locked    map[JobID]Money // per-job locked amounts
}

type Identity struct {
	NodeID NodeID
	PubKey []byte // Ed25519 in v0, opaque
	Pool   PoolID // empty if solo
}

type Reputation struct {
	NodeID          NodeID
	EarnedScore     int64 // grown by passed audits
	DonatedVerified Money // total verified-donated compute value
	PoolEndorsement int64 // additional rep from current pool (revocable)
}

type AuditOutcome struct {
	ID          AuditID
	JobID       JobID
	Worker      NodeID // worker whose output was audited; AuditEngine populates from job.Worker
	Verifiers   []NodeID
	Similarity  float64 // 0..1 (1.0 = bit-exact)
	Pass        bool
	Severity    float64 // 0=clean, 1=egregious; drives slash formula
	PerformedAt time.Time
}

type Pool struct {
	ID          PoolID
	Tier        int     // 1..5
	Tax         float64 // 0..0.1; additional rate above network tax
	Operator    NodeID
	Members     []NodeID
	KYCRequired bool
	TotalStake  Money
	Volume      Money // 30-day rolling (v0: unbounded counter)
}

type TelemetryEvent struct {
	Kind    string // "slash", "audit_fail", "pool_join", etc.
	Payload map[string]any
	At      time.Time
}
