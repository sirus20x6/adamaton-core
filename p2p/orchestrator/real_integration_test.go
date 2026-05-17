//go:build integration

// real_integration_test.go runs the orchestrator end-to-end against the
// REAL ledger, audit, and federation engines from Parts 2/3/4. It is the
// counterpart to integration_test.go which uses the testharness stubs.
//
// Run with:
//
//	GOWORK=off go test -tags integration -run TestRealEngineIntegration ./p2p/orchestrator/...
//
// The test wires:
//
//   - ledger.New()                  — real economic engine
//   - audit.NewEngineWithSeed(42)   — real audit engine (seeded for reproducibility)
//   - federation.New()              — real federation engine
//   - HonestMock as the audit's ReferenceComputer
//   - A routingProvider that uses HonestMock for "honest" job IDs and
//     MaliciousMock(FraudRate=1) for "malicious" job IDs, so audit replays
//     produce a high-similarity match for honest jobs and a near-zero match
//     for malicious ones.
//
// The orchestrator is configured with HighValueAuditThreshold=0 so every
// job goes through ForceAudit deterministically (the audit engine's
// probabilistic rate would only audit ~5% by default).
//
// Bootstrap caveat. The federation engine implements the design's
// "donation-to-start" rule strictly: EffectiveReputationCap is bounded by
// min(EarnedScore, SoloCap) AND by DonatedVerified. A new node with zero
// of both has cap 0 and can take no jobs. The design says donation
// generates rep via audited donation work, but the v0 federation impl
// only bumps DonatedVerified (the ceiling), not EarnedScore (the score
// itself), so the chicken-and-egg breaks the cold start. This test
// simulates the post-bootstrap state by directly bumping EarnedScore via
// warmup OnAuditOutcome calls before submitting paid jobs. A clean fix
// would add a "donation audits credit EarnedScore" rule somewhere — but
// that's an interface/policy decision held for post-v0.

package orchestrator_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/audit"
	"github.com/sirus20x6/adamaton-core/p2p/federation"
	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/ledger"
	"github.com/sirus20x6/adamaton-core/p2p/orchestrator"
	"github.com/sirus20x6/adamaton-core/p2p/providers"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// routingProvider dispatches Run to one of two underlying providers based
// on a per-job predicate. Quote always delegates to the honest path.
type routingProvider struct {
	honest      iface.ComputeProvider
	malicious   iface.ComputeProvider
	isMalicious func(job types.Job) bool
}

func (r *routingProvider) Quote(job types.Job) (types.Money, bool) {
	return r.honest.Quote(job)
}

func (r *routingProvider) Run(job types.Job) (types.JobReceipt, error) {
	if r.isMalicious(job) {
		return r.malicious.Run(job)
	}
	return r.honest.Run(job)
}

var _ iface.ComputeProvider = (*routingProvider)(nil)

// providerAsRefComputer adapts a ComputeProvider into a ReferenceComputer
// by unwrapping the JobReceipt.Output. Used so the audit engine can use
// HonestMock (a ComputeProvider) as its replay backend; the audit
// interface needs just the bytes, not the whole receipt.
type providerAsRefComputer struct{ inner iface.ComputeProvider }

func (p providerAsRefComputer) Compute(job types.Job) ([]byte, error) {
	rcpt, err := p.inner.Run(job)
	if err != nil {
		return nil, err
	}
	return rcpt.Output, nil
}

var _ iface.ReferenceComputer = providerAsRefComputer{}

func TestRealEngineIntegration(t *testing.T) {
	// --- engines ------------------------------------------------------
	led := ledger.New()
	aud := audit.NewEngineWithSeed(42)
	fed := federation.New()

	// Wire the audit's ReferenceComputer to a deterministic honest mock.
	// Adapt HonestMock (a ComputeProvider) into a ReferenceComputer by
	// unwrapping its JobReceipt.Output.
	refComputer := providerAsRefComputer{inner: providers.NewHonestMock(types.PrecisionFP16)}
	aud.SetReferenceComputer(refComputer)

	// --- providers ----------------------------------------------------
	honestProv := providers.NewHonestMock(types.PrecisionFP16)
	// FraudRate=1.0 means every Run returns a random vector unrelated to
	// the payload (won't match the honest reference).
	maliciousProv := providers.NewMaliciousMock(types.PrecisionFP16, 1.0, 7)
	prov := &routingProvider{
		honest:      honestProv,
		malicious:   maliciousProv,
		isMalicious: func(j types.Job) bool { return strings.HasPrefix(string(j.ID), "mal-") },
	}

	// --- orchestrator -------------------------------------------------
	cfg := orchestrator.OrchestratorConfig{
		StakeMultiplier: map[types.JobCategory]float64{
			types.JobEmbedding: 10.0,
			types.JobRerank:    10.0,
		},
		HighValueAuditThreshold: 0, // force-audit every job
	}
	o := &orchestrator.Orchestrator{
		Ledger:     led,
		Audit:      aud,
		Federation: fed,
		Provider:   prov,
		Config:     cfg,
	}

	// --- workers ------------------------------------------------------
	workers := []types.NodeID{"worker-A", "worker-B", "worker-C"}
	publisher := types.NodeID("publisher-X")

	for _, w := range workers {
		// Stake covers ~33 jobs × 10 USDC lock; 1000 is comfortable.
		if err := led.DepositStakeAs(w, 1000*types.USDC); err != nil {
			t.Fatalf("DepositStake(%s): %v", w, err)
		}

		// Bootstrap reputation (see file comment on the chicken-and-egg).
		// 100 warmup passed audits + 200 USDC donation gets each worker
		// to EffectiveReputationCap = min(min(100, SoloCap=100), 200) = 100.
		// The buffer accommodates the asymmetric pass(+1) / fail(-10) curve
		// in federation: a worker with 4 malicious jobs in this scenario
		// loses 40 rep but still has 60+ left to keep taking 1 USDC jobs.
		for i := 0; i < 100; i++ {
			err := fed.OnAuditOutcome(types.AuditOutcome{
				ID:          types.AuditID("warmup-" + string(w) + "-" + strconv.Itoa(i)),
				JobID:       types.JobID("warmup-job-" + string(w) + "-" + strconv.Itoa(i)),
				Worker:      w,
				Pass:        true,
				Similarity:  1.0,
				PerformedAt: time.Now(),
			})
			if err != nil {
				t.Fatalf("warmup audit %s: %v", w, err)
			}
		}
		if err := fed.AddDonationCredit(w, 200*types.USDC); err != nil {
			t.Fatalf("AddDonationCredit(%s): %v", w, err)
		}

		// Register as a verifier (weight 1, solo).
		if err := aud.RegisterVerifier(w, 1, ""); err != nil {
			t.Fatalf("RegisterVerifier(%s): %v", w, err)
		}
	}

	// Sanity-check the bootstrap.
	for _, w := range workers {
		if cap := fed.EffectiveReputationCap(w); cap < 1 {
			t.Fatalf("worker %s rep cap %d, want >= 1", w, cap)
		}
	}

	preReserve, _ := led.InsuranceReserve()

	// --- run scenario -------------------------------------------------
	const (
		numJobs    = 100
		fraudCount = 10
	)

	var (
		honestPasses     int
		maliciousSlashes int
		submitErrors     int
	)

	for i := 0; i < numJobs; i++ {
		var jobID types.JobID
		if i < fraudCount {
			jobID = types.JobID("mal-" + strconv.Itoa(i))
		} else {
			jobID = types.JobID("honest-" + strconv.Itoa(i-fraudCount))
		}
		worker := workers[i%len(workers)]

		job := types.Job{
			ID:        jobID,
			Category:  types.JobEmbedding,
			Model:     "BGE-M3",
			Precision: types.PrecisionFP16,
			Payload:   []byte("payload-" + string(jobID)),
			Value:     1 * types.USDC,
			OfferedAt: time.Now(),
			Publisher: publisher,
			Worker:    worker,
		}

		outcome, err := o.Submit(job)
		if err != nil {
			t.Errorf("Submit(%s) errored: %v", jobID, err)
			submitErrors++
			continue
		}

		// Classify by the orchestrator's reported outcome.
		switch {
		case outcome.SlashFraction >= 1.0:
			maliciousSlashes++
		case outcome.PaidToWorker > 0 && outcome.SlashFraction == 0:
			honestPasses++
		default:
			t.Errorf("unexpected outcome for %s: paid=%d slashFraction=%v",
				jobID, outcome.PaidToWorker, outcome.SlashFraction)
		}
	}

	// --- assertions ---------------------------------------------------
	if submitErrors != 0 {
		t.Fatalf("submit errors: %d (want 0)", submitErrors)
	}
	if honestPasses != numJobs-fraudCount {
		t.Errorf("honest passes: got %d, want %d", honestPasses, numJobs-fraudCount)
	}
	if maliciousSlashes != fraudCount {
		t.Errorf("malicious slashes: got %d, want %d", maliciousSlashes, fraudCount)
	}

	// Insurance reserve must have grown. Expected: ~0.9 USDC from network
	// tax on honest jobs (90 × 0.01 USDC) + 100 USDC from slashed stake
	// (10 × 10 USDC). Be loose on the exact figure (rounding); just check
	// it's in a sane band.
	postReserve, _ := led.InsuranceReserve()
	reserveGrowth := postReserve - preReserve
	if reserveGrowth < 50*types.USDC || reserveGrowth > 200*types.USDC {
		t.Errorf("insurance reserve growth: got %d micro-USDC, want roughly 100 USDC ± noise",
			reserveGrowth)
	}

	// Reputation: every worker should have at least the warmup 10 + ~30
	// extra passes minus ~3 malicious failures (-30 each). The malicious
	// workers' EarnedScore can drop to near zero or stay positive depending
	// on the round-robin spread; assert at least the warmup is intact for
	// any worker that handled only honest jobs in this round-robin. With
	// numJobs=100, fraudCount=10, 3 workers, round-robin places malicious
	// at indices 0..9 and the rotation makes some workers carry more
	// malicious load than others. Assert that NO worker has negative or
	// zero rep — the warmup baseline plus +1 per pass should keep all of
	// them positive.
	for _, w := range workers {
		rep, err := fed.GetReputation(w)
		if err != nil {
			t.Fatalf("GetReputation(%s): %v", w, err)
		}
		if rep.EarnedScore <= 0 {
			t.Errorf("worker %s EarnedScore = %d, want > 0", w, rep.EarnedScore)
		}
	}

	// Telemetry: federation should have emitted at least one event per
	// slashed job and per settled job. Drain and count by kind.
	events := fed.DrainEvents()
	kinds := map[string]int{}
	for _, e := range events {
		kinds[e.Kind]++
	}
	if kinds["job_slashed"] < fraudCount {
		t.Errorf("expected ≥%d job_slashed events, got %d", fraudCount, kinds["job_slashed"])
	}
	if kinds["job_settled"] < numJobs-fraudCount {
		t.Errorf("expected ≥%d job_settled events, got %d", numJobs-fraudCount, kinds["job_settled"])
	}

	t.Logf("real-engine integration: %d honest passes / %d malicious slashes; "+
		"reserve grew %d micro-USDC; %d telemetry events across %d kinds",
		honestPasses, maliciousSlashes, reserveGrowth, len(events), len(kinds))
}
