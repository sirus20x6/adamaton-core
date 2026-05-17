// Package iface declares the engine interfaces of the p2p compute network.
//
// LOCAL COPY (Part 3): owned by Part 1. Verbatim from
// docs/p2p-plan/01-contracts.md so Part 3 can compile in isolation. Part 3
// will rebase onto Part 1's canonical files once they land.
package iface

import "github.com/sirus20x6/adamaton-core/p2p/types"

// AuditEngine is the verification engine. Part 3 implements this.
type AuditEngine interface {
	// SubmitJobForAudit decides probabilistically whether to audit; if
	// audited, performs the replay and returns the outcome. If not audited,
	// returns (audited=false, nil, nil).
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
}

// ReferenceComputer runs the same model the worker claimed to run.
// v0 ships a mock; v1+ wires the real BGE-M3 path.
type ReferenceComputer interface {
	Compute(job types.Job) ([]byte, error)
}
