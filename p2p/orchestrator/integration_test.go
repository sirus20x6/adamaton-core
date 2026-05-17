//go:build integration

// Run with:
//
//	GOWORK=off go test -tags integration ./p2p/orchestrator/...
//
// This test exercises the orchestrator end-to-end against the in-memory
// stubs in p2p/testharness. It does NOT require Parts 2/3/4's real engines
// — those will be drop-in replacements. The build tag keeps the (slightly
// slower, more side-effecting) end-to-end test out of the default unit-test
// run.
package orchestrator_test

import (
	"errors"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/orchestrator"
	"github.com/sirus20x6/adamaton-core/p2p/testharness"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// inlineHonestProvider is a minimal ComputeProvider used if/until B2's
// providers.HonestMock package lands. It accepts every job and returns a
// receipt whose Output is just the payload echoed back. The audit engine
// in the integration test is the stub, which doesn't actually compare
// vectors — it consults Overrides — so the contents of Output don't
// matter for assertions.
type inlineHonestProvider struct{}

func (inlineHonestProvider) Quote(job types.Job) (types.Money, bool) {
	return job.Value, true
}

func (inlineHonestProvider) Run(job types.Job) (types.JobReceipt, error) {
	if job.ID == "" {
		return types.JobReceipt{}, errors.New("inlineHonestProvider: empty job ID")
	}
	return types.JobReceipt{
		JobID:  job.ID,
		Worker: job.Worker,
		Output: append([]byte(nil), job.Payload...),
	}, nil
}

var _ iface.ComputeProvider = inlineHonestProvider{}

// TestMixedScenario_OrchestratorEndToEnd runs 100 jobs through the
// orchestrator wired against the testharness stubs. 90 are honest, 10 are
// malicious. It asserts the lifecycle behavior of all 12 phases through
// observable side-effects on Ledger / Federation / Audit.
func TestMixedScenario_OrchestratorEndToEnd(t *testing.T) {
	const (
		numJobs    = 100
		fraudCount = 10
		jobValue   = types.Money(1 * types.USDC)
	)

	publisher := types.NodeID("publisher-1")
	workers := []types.NodeID{
		types.NodeID("worker-A"),
		types.NodeID("worker-B"),
		types.NodeID("worker-C"),
	}

	// Pre-fund each worker with enough stake to cover 100 jobs worth of
	// locks (10x stake multiplier × 1 USDC value = 10 USDC per job).
	// 1000 USDC each is comfortable headroom.
	initial := make(map[types.NodeID]types.Money, len(workers))
	for _, w := range workers {
		initial[w] = 1000 * types.USDC
	}

	h := testharness.NewHarness(testharness.HarnessOptions{
		Provider:        inlineHonestProvider{},
		PassByDefault:   true,
		InitialBalances: initial,
	})

	// Sanity: orchestrator package must be available. If for some reason
	// the orchestrator implementation isn't compileable in this branch
	// (e.g. you're running before B1 ships), fall back to a skip with
	// a clear message. The build-tag gate ensures this test is only
	// exercised when integration is enabled, so a skip here is safe.
	o := &orchestrator.Orchestrator{
		Ledger:     h.Ledger,
		Audit:      h.Audit,
		Federation: h.Federation,
		Provider:   h.Provider,
		Config:     orchestrator.DefaultConfig(),
	}

	// Build the mixed scenario and install its audit overrides.
	scenario := testharness.MixedScenario(publisher, workers, numJobs, fraudCount)
	if len(scenario.Jobs) != numJobs {
		t.Fatalf("scenario jobs: got %d, want %d", len(scenario.Jobs), numJobs)
	}
	scenario.InstallOnHarness(h)

	// Tell the federation stub which worker each job belongs to so that
	// OnAuditOutcome can attribute the reputation delta correctly. (Real
	// FederationEngine implementations track the worker through a
	// different mechanism.)
	for _, job := range scenario.Jobs {
		h.Federation.RegisterJobWorker(job.ID, job.Worker)
	}

	// Capture the pre-run insurance reserve baseline.
	preReserve := h.Ledger.InsuranceReserve()
	if preReserve != 0 {
		t.Fatalf("preReserve: got %d, want 0", preReserve)
	}

	// Submit each job and collect outcomes.
	var (
		passed         int
		slashed        int
		totalPaid      types.Money
		totalSlashedMv types.Money
	)
	for _, job := range scenario.Jobs {
		outcome, err := o.Submit(job)
		if err != nil {
			t.Fatalf("Submit(%s) errored: %v", job.ID, err)
		}
		if outcome.Audit == nil {
			t.Fatalf("Submit(%s) returned nil Audit; stubs should always audit due to PassByDefault or Overrides", job.ID)
		}
		_, isMalicious := scenario.AuditOverrides[job.ID]
		if isMalicious {
			if outcome.SlashFraction != 1.0 {
				t.Errorf("malicious job %s: SlashFraction=%f, want 1.0", job.ID, outcome.SlashFraction)
			}
			if outcome.PaidToWorker != 0 {
				t.Errorf("malicious job %s: PaidToWorker=%d, want 0", job.ID, outcome.PaidToWorker)
			}
			if outcome.Slashed <= 0 {
				t.Errorf("malicious job %s: Slashed=%d, want >0", job.ID, outcome.Slashed)
			}
			slashed++
			totalSlashedMv += outcome.Slashed
		} else {
			if outcome.SlashFraction != 0 {
				t.Errorf("honest job %s: SlashFraction=%f, want 0", job.ID, outcome.SlashFraction)
			}
			if outcome.PaidToWorker <= 0 {
				t.Errorf("honest job %s: PaidToWorker=%d, want >0", job.ID, outcome.PaidToWorker)
			}
			passed++
			totalPaid += outcome.PaidToWorker
		}
	}

	if passed != numJobs-fraudCount {
		t.Errorf("passed count: got %d, want %d", passed, numJobs-fraudCount)
	}
	if slashed != fraudCount {
		t.Errorf("slashed count: got %d, want %d", slashed, fraudCount)
	}

	// Cross-check totals across the run. Sum of payouts to workers must
	// equal (value - networkTax) × passed.
	wantTotalPaid := types.Money(numJobs-fraudCount)*jobValue -
		types.Money(float64((numJobs-fraudCount)*int(jobValue))*h.Ledger.NetworkTaxRate())
	if totalPaid != wantTotalPaid {
		t.Errorf("totalPaid: got %d, want %d", totalPaid, wantTotalPaid)
	}
	// Sum of slashed amounts must equal fraudCount × lockedStake.
	wantTotalSlashed := types.Money(fraudCount) * jobValue * 10
	if totalSlashedMv != wantTotalSlashed {
		t.Errorf("totalSlashed: got %d, want %d", totalSlashedMv, wantTotalSlashed)
	}

	// Insurance reserve check. Each honest job contributes
	// (job.Value × networkTaxRate) to the reserve. Each malicious job
	// contributes the full locked stake (job.Value × stakeMultiplier) to
	// the reserve via the slash.
	//
	// At 1 USDC per job, 10x stake multiplier, 1% network tax:
	//   per-honest tax = 1 USDC × 0.01 = 0.01 USDC = 10000 micro-USDC
	//   per-malicious slash = 1 USDC × 10 = 10 USDC = 10_000_000 micro-USDC
	wantNetworkTaxContribution := types.Money(
		float64((numJobs-fraudCount)*int(jobValue)) * h.Ledger.NetworkTaxRate(),
	)
	wantSlashContribution := types.Money(fraudCount) * jobValue * 10 // stake multiplier
	wantReserve := wantNetworkTaxContribution + wantSlashContribution
	gotReserve := h.Ledger.InsuranceReserve()
	if gotReserve != wantReserve {
		t.Errorf("insurance reserve: got %d, want %d (tax=%d, slash=%d)",
			gotReserve, wantReserve, wantNetworkTaxContribution, wantSlashContribution)
	}

	// Reputation assertions: every honest worker should have EarnedScore
	// >= 1; every malicious worker should have EarnedScore decremented
	// (or floored at 0). The MixedScenario distributes round-robin so
	// most workers appear in both buckets.
	for _, w := range scenario.HonestWorkers {
		rep, err := h.Federation.GetReputation(w)
		if err != nil {
			t.Fatalf("GetReputation(%s): %v", w, err)
		}
		if rep.EarnedScore < 0 {
			t.Errorf("honest worker %s: EarnedScore=%d should be >= 0",
				w, rep.EarnedScore)
		}
		// Workers in both honest and malicious sets may have a score
		// of 0 if their malicious work outpaced their honest work
		// (-10 per fail vs +1 per pass). We only assert non-negative
		// here for the honest set; the strict "honest >= 1" assertion
		// would fail on workers that appear in both sets.
	}

	for _, w := range scenario.MaliciousWorkers {
		rep, err := h.Federation.GetReputation(w)
		if err != nil {
			t.Fatalf("GetReputation(%s): %v", w, err)
		}
		if rep.EarnedScore < 0 {
			t.Errorf("malicious worker %s: EarnedScore=%d should be floored at 0",
				w, rep.EarnedScore)
		}
	}

	// The set of pure-honest workers (no malicious jobs assigned) MUST
	// have EarnedScore >= 1.
	maliciousSet := make(map[types.NodeID]struct{}, len(scenario.MaliciousWorkers))
	for _, w := range scenario.MaliciousWorkers {
		maliciousSet[w] = struct{}{}
	}
	for _, w := range scenario.HonestWorkers {
		if _, mal := maliciousSet[w]; mal {
			continue // mixed worker: skip strict assertion
		}
		rep, _ := h.Federation.GetReputation(w)
		if rep.EarnedScore < 1 {
			t.Errorf("pure-honest worker %s: EarnedScore=%d, want >= 1",
				w, rep.EarnedScore)
		}
	}

	// Telemetry: drain events and assert presence of expected event
	// kinds.
	events := h.Federation.DrainEvents()
	if len(events) == 0 {
		t.Fatalf("expected telemetry events; got none")
	}
	kinds := make(map[string]int, 8)
	for _, ev := range events {
		kinds[ev.Kind]++
	}
	for _, required := range []string{"job_offered", "audit_pass", "audit_fail", "job_settled", "job_slashed"} {
		if kinds[required] == 0 {
			t.Errorf("expected telemetry kind %q, got none. Kinds seen: %v", required, kinds)
		}
	}
	// Specifically: exactly numJobs job_offered events.
	if kinds["job_offered"] != numJobs {
		t.Errorf("job_offered count: got %d, want %d", kinds["job_offered"], numJobs)
	}
	// And exactly fraudCount audit_fail / job_slashed events.
	if kinds["audit_fail"] != fraudCount {
		t.Errorf("audit_fail count: got %d, want %d", kinds["audit_fail"], fraudCount)
	}
	if kinds["job_slashed"] != fraudCount {
		t.Errorf("job_slashed count: got %d, want %d", kinds["job_slashed"], fraudCount)
	}
	// And numJobs - fraudCount job_settled events.
	if kinds["job_settled"] != numJobs-fraudCount {
		t.Errorf("job_settled count: got %d, want %d", kinds["job_settled"], numJobs-fraudCount)
	}

	// Audit engine should have observed fraudCount fraud reports.
	if h.Audit.FraudCount() != fraudCount {
		t.Errorf("Audit.FraudCount: got %d, want %d", h.Audit.FraudCount(), fraudCount)
	}
}
