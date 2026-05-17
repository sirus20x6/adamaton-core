// Package types defines shared types for the P2P compute network. See docs/p2p-plan/01-contracts.md for the canonical contract.
package types

import "time"

// Gwei is the internal unit of account: 10^-9 ETH (one billionth of an ether).
// 1 ETH == 1_000_000_000 Gwei. int64 holds up to ~9.2 billion ETH, plenty.
//
// v0 used "Money" (labelled micro-USDC) here. v1.0 renames to Gwei to reflect
// the fiat-free, ETH-native accounting model in docs/p2p-plan/v1-eth-foundation.md.
// Magnitudes are unchanged: callers that previously used Money×10⁻⁶ USDC math now
// use Gwei×10⁻⁹ ETH math with the same int64 ranges.
type Gwei int64

const (
	Gwei1    Gwei = 1
	MilliETH Gwei = 1_000_000     // 0.001 ETH = 10^6 gwei
	ETH      Gwei = 1_000_000_000 // 1 ETH    = 10^9 gwei
)

type NodeID string
type PoolID string
type JobID string
type AuditID string

type JobCategory string

const (
	JobEmbedding JobCategory = "embedding"
	JobRerank    JobCategory = "rerank"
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
	Value     Gwei      // gross price the publisher pays (pre-tax)
	OfferedAt time.Time
	Publisher NodeID
	Worker    NodeID // set on acceptance
}

type JobReceipt struct {
	JobID  JobID
	Worker NodeID
	Output []byte // serialized output (cosine vector or rerank scores)
	DoneAt time.Time
}

type Stake struct {
	NodeID    NodeID
	Available Gwei           // free, withdrawable
	Locked    map[JobID]Gwei // per-job locked amounts
}

type Identity struct {
	NodeID NodeID
	PubKey []byte // Ed25519 in v0, opaque
	Pool   PoolID // empty if solo
}

type Reputation struct {
	NodeID          NodeID
	EarnedScore     int64 // grown by passed audits; signed (negative on heavy slashing)
	DonatedVerified Gwei  // total verified-donated compute value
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
	TotalStake  Gwei
	Volume      Gwei // 30-day rolling (v0: unbounded counter)
}

type TelemetryEvent struct {
	Kind    string // "slash", "audit_fail", "pool_join", etc.
	Payload map[string]any
	At      time.Time
}
