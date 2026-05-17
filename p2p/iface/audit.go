package iface

import (
	"context"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

type AuditEngine interface {
	// Decides probabilistically whether to audit; if audited, performs replay
	// and returns the outcome. If not audited, returns (audited=false, nil, nil).
	SubmitJobForAudit(job types.Job, receipt types.JobReceipt) (audited bool, outcome *types.AuditOutcome, err error)

	// ForceAudit triggers an audit deterministically (high-value, suspicious).
	ForceAudit(job types.Job, receipt types.JobReceipt) (types.AuditOutcome, error)

	// CurrentAuditRate returns the rate for a given (category, node).
	CurrentAuditRate(category types.JobCategory, node types.NodeID) float64

	// ReportDetectedFraud feeds back into the control law.
	ReportDetectedFraud(outcome types.AuditOutcome)

	// RegisterVerifier adds a node to the auditor pool with stake-backed weight
	// and pool affiliation (used for verifier-independence selection).
	RegisterVerifier(node types.NodeID, weight int64, pool types.PoolID) error

	// SetReferenceComputer wires the model runner used by verifiers.
	// For v0, this is BGE-M3 via the octen package or a mock.
	SetReferenceComputer(rc ReferenceComputer)

	// SetOnchainPoster wires an optional v1.0 hook that posts finalized
	// audit outcomes to the on-chain Audit.sol contract. Engines that don't
	// have a poster simply skip the on-chain step. Passing nil disables it.
	SetOnchainPoster(poster OnchainPoster)
}

// ReferenceComputer runs the same model the worker claimed to run.
// v0 ships a mock; v1+ wires the real BGE-M3 path.
type ReferenceComputer interface {
	Compute(job types.Job) ([]byte, error)
}

// OnchainPoster posts finalized audit outcomes to the on-chain Audit
// contract. The audit engine calls PostOutcome after finalize-ready outcomes
// pass local control-law checks. The verifiers slice carries the NodeIDs of
// the verifier set the outcome was produced from; the signatures slice is
// the corresponding M-of-N attestation set used by Audit.sol's
// postOutcome() function.
//
// Implementations return the on-chain tx hash on success (raw 32 bytes).
type OnchainPoster interface {
	PostOutcome(ctx context.Context, outcome types.AuditOutcome, verifiers []types.NodeID, signatures [][]byte) (txHash []byte, err error)
}
