package testharness

import (
	"errors"
	"testing"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// inlineMockProvider is a minimal ComputeProvider used by the harness tests
// when B2's providers package hasn't shipped HonestMock yet. It accepts
// every job and returns a receipt with the payload echoed as the output.
type inlineMockProvider struct{}

func (inlineMockProvider) Quote(job types.Job) (types.Money, bool) { return job.Value, true }

func (inlineMockProvider) Run(job types.Job) (types.JobReceipt, error) {
	if job.ID == "" {
		return types.JobReceipt{}, errors.New("empty job ID")
	}
	return types.JobReceipt{
		JobID:  job.ID,
		Worker: job.Worker,
		Output: append([]byte(nil), job.Payload...),
	}, nil
}

var _ iface.ComputeProvider = inlineMockProvider{}

func TestNewHarness_BasicWiring(t *testing.T) {
	h := NewHarness(HarnessOptions{
		Provider:      inlineMockProvider{},
		PassByDefault: true,
		InitialBalances: map[types.NodeID]types.Money{
			"worker-1": 100 * types.USDC,
		},
	})
	if h.Ledger == nil || h.Audit == nil || h.Federation == nil {
		t.Fatalf("harness components nil: %+v", h)
	}
	if h.Provider == nil {
		t.Fatalf("harness provider nil")
	}
	st, err := h.Ledger.GetStake("worker-1")
	if err != nil {
		t.Fatalf("GetStake: %v", err)
	}
	if st.Available != 100*types.USDC {
		t.Fatalf("Available: got %d, want %d", st.Available, 100*types.USDC)
	}
	if !h.Audit.PassByDefault {
		t.Fatalf("PassByDefault not propagated")
	}
}

func TestHarness_FundNodeAndCreatePool(t *testing.T) {
	h := NewHarness(HarnessOptions{Provider: inlineMockProvider{}})
	h.FundNode("worker-2", 50*types.USDC)
	st, _ := h.Ledger.GetStake("worker-2")
	if st.Available != 50*types.USDC {
		t.Fatalf("FundNode Available: got %d, want %d", st.Available, 50*types.USDC)
	}

	poolID := h.CreatePool("operator-1", 0.005)
	if poolID == "" {
		t.Fatalf("CreatePool returned empty pool ID")
	}
	p, err := h.Federation.GetPool(poolID)
	if err != nil {
		t.Fatalf("GetPool: %v", err)
	}
	if p.Operator != "operator-1" {
		t.Fatalf("pool operator: got %s, want operator-1", p.Operator)
	}
	if p.Tax != 0.005 {
		t.Fatalf("pool tax: got %f, want 0.005", p.Tax)
	}
}

func TestHarness_NilProviderPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic on nil Provider")
		}
	}()
	_ = NewHarness(HarnessOptions{Provider: nil})
}

func TestScenario_Honest(t *testing.T) {
	s := HonestEmbeddingScenario("pub", "worker")
	if len(s.Jobs) != 1 {
		t.Fatalf("Jobs: got %d, want 1", len(s.Jobs))
	}
	if s.ExpectedPasses != 1 || s.ExpectedSlashes != 0 {
		t.Fatalf("Honest: passes=%d slashes=%d, want 1/0", s.ExpectedPasses, s.ExpectedSlashes)
	}
	if len(s.AuditOverrides) != 0 {
		t.Fatalf("Honest should have no overrides, got %d", len(s.AuditOverrides))
	}
	if s.Jobs[0].Publisher != "pub" || s.Jobs[0].Worker != "worker" {
		t.Fatalf("Honest job pub/worker: got %s/%s", s.Jobs[0].Publisher, s.Jobs[0].Worker)
	}
}

func TestScenario_Malicious(t *testing.T) {
	s := MaliciousEmbeddingScenario("pub", "bad-worker", 0.9)
	if len(s.Jobs) != 1 {
		t.Fatalf("Jobs: got %d, want 1", len(s.Jobs))
	}
	if s.ExpectedPasses != 0 || s.ExpectedSlashes != 1 {
		t.Fatalf("Malicious: passes=%d slashes=%d, want 0/1", s.ExpectedPasses, s.ExpectedSlashes)
	}
	if len(s.AuditOverrides) != 1 {
		t.Fatalf("Malicious overrides: got %d, want 1", len(s.AuditOverrides))
	}
	oc, ok := s.AuditOverrides[s.Jobs[0].ID]
	if !ok || oc.Pass {
		t.Fatalf("override missing or unexpectedly passing: %+v", oc)
	}
	if oc.Severity != 0.9 {
		t.Fatalf("severity: got %f, want 0.9", oc.Severity)
	}
}

func TestScenario_Mixed(t *testing.T) {
	workers := []types.NodeID{"w1", "w2", "w3"}
	s := MixedScenario("pub", workers, 100, 10)
	if len(s.Jobs) != 100 {
		t.Fatalf("Jobs: got %d, want 100", len(s.Jobs))
	}
	if s.ExpectedPasses != 90 || s.ExpectedSlashes != 10 {
		t.Fatalf("Mixed: passes=%d slashes=%d, want 90/10", s.ExpectedPasses, s.ExpectedSlashes)
	}
	if len(s.AuditOverrides) != 10 {
		t.Fatalf("Mixed overrides: got %d, want 10", len(s.AuditOverrides))
	}
	// Every worker should appear in at least one of honest or malicious.
	all := map[types.NodeID]struct{}{}
	for _, w := range s.HonestWorkers {
		all[w] = struct{}{}
	}
	for _, w := range s.MaliciousWorkers {
		all[w] = struct{}{}
	}
	for _, w := range workers {
		if _, ok := all[w]; !ok {
			t.Errorf("worker %s appeared in neither honest nor malicious set", w)
		}
	}
}

func TestScenario_InstallOnHarness(t *testing.T) {
	h := NewHarness(HarnessOptions{Provider: inlineMockProvider{}, PassByDefault: true})
	s := MaliciousEmbeddingScenario("pub", "bad", 0.9)
	s.InstallOnHarness(h)
	jobID := s.Jobs[0].ID
	// Verify the audit stub now returns the override.
	audited, oc, err := h.Audit.SubmitJobForAudit(s.Jobs[0], types.JobReceipt{})
	if err != nil {
		t.Fatalf("SubmitJobForAudit: %v", err)
	}
	if !audited || oc == nil {
		t.Fatalf("expected audited outcome after Install")
	}
	if oc.Pass {
		t.Fatalf("expected install to make audit fail for job %s", jobID)
	}
}
