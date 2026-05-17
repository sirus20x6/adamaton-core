// Package types holds the shared types for the p2p compute network.
//
// LOCAL COPY (Part 3): These types are owned by Part 1's foundation work.
// This file is a verbatim copy of the type contract from
// docs/p2p-plan/01-contracts.md and exists so Part 3 (audit) can compile
// before Part 1 lands. Replace via rebase once Part 1 ships
// core/p2p/types/types.go on a shared branch.
package types

import "time"

// Money is the internal unit of account: micro-USDC (1e-6 USDC).
// 1 USDC == 1_000_000 Money. int64 holds up to ~9.2 trillion USDC.
type Money int64

const (
	MicroUSDC Money = 1
	MilliUSDC Money = 1_000
	USDC      Money = 1_000_000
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
	Value     Money     // gross price the publisher pays (pre-tax)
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
