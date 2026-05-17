package testharness

import (
	"fmt"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// Scenario is a pre-built workload definition for an integration test. It
// carries the jobs to submit, the expected aggregate pass/slash counts, and
// per-job audit overrides that pin honest vs. malicious behavior. The
// caller installs AuditOverrides onto the harness's StubAudit before
// submitting the jobs.
type Scenario struct {
	// Jobs is the list of jobs the test should submit, in order. Each
	// job's Publisher and Worker are pre-populated.
	Jobs []types.Job

	// ExpectedPasses is the number of jobs whose audit should pass.
	ExpectedPasses int

	// ExpectedSlashes is the number of jobs whose audit should fail and
	// result in a slash.
	ExpectedSlashes int

	// AuditOverrides maps job IDs to the audit outcome the StubAudit
	// should return. Jobs not in this map fall through to the stub's
	// PassByDefault behavior.
	AuditOverrides map[types.JobID]types.AuditOutcome

	// HonestWorkers and MaliciousWorkers list the distinct worker NodeIDs
	// the scenario expects to settle vs. slash. Useful for the
	// integration test when asserting per-worker reputation deltas.
	HonestWorkers    []types.NodeID
	MaliciousWorkers []types.NodeID
}

// HonestEmbeddingScenario builds a single-job scenario: an embedding job
// from publisher to worker that the audit will pass.
func HonestEmbeddingScenario(publisher, worker types.NodeID) Scenario {
	job := types.Job{
		ID:        types.JobID(fmt.Sprintf("honest-%s-%s", publisher, worker)),
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP16,
		Payload:   []byte("hello world"),
		Value:     1 * types.USDC,
		OfferedAt: time.Now(),
		Publisher: publisher,
		Worker:    worker,
	}
	return Scenario{
		Jobs:            []types.Job{job},
		ExpectedPasses:  1,
		ExpectedSlashes: 0,
		AuditOverrides:  map[types.JobID]types.AuditOutcome{},
		HonestWorkers:   []types.NodeID{worker},
	}
}

// MaliciousEmbeddingScenario builds a single-job scenario whose audit
// will fail with the given severity (0..1). severity >= 0.7 should
// result in a full slash through the orchestrator's severity curve.
func MaliciousEmbeddingScenario(publisher, worker types.NodeID, severity float64) Scenario {
	job := types.Job{
		ID:        types.JobID(fmt.Sprintf("malicious-%s-%s", publisher, worker)),
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP16,
		Payload:   []byte("hello world"),
		Value:     1 * types.USDC,
		OfferedAt: time.Now(),
		Publisher: publisher,
		Worker:    worker,
	}
	bad := badOutcomeFor(job, severity)
	return Scenario{
		Jobs:            []types.Job{job},
		ExpectedPasses:  0,
		ExpectedSlashes: 1,
		AuditOverrides: map[types.JobID]types.AuditOutcome{
			job.ID: bad,
		},
		MaliciousWorkers: []types.NodeID{worker},
	}
}

// MixedScenario builds a scenario of n total jobs from a single publisher,
// distributed round-robin across the given workers. fraudCount of those
// jobs are marked malicious (severity 0.9 → full slash); the rest pass.
//
// The malicious jobs are interleaved across all workers: every worker is
// expected to do both honest and malicious work (so the reputation deltas
// land on the same workers). If fraudCount >= n, every job is malicious.
// If fraudCount <= 0, no jobs are malicious.
//
// Job IDs are "mixed-<index>". Each job has Value = 1 USDC and category
// embedding.
func MixedScenario(publisher types.NodeID, workers []types.NodeID, n int, fraudCount int) Scenario {
	if len(workers) == 0 {
		panic("testharness: MixedScenario requires at least one worker")
	}
	if n < 0 {
		n = 0
	}
	if fraudCount < 0 {
		fraudCount = 0
	}
	if fraudCount > n {
		fraudCount = n
	}

	jobs := make([]types.Job, 0, n)
	overrides := make(map[types.JobID]types.AuditOutcome, fraudCount)

	// We pick a deterministic spread of malicious indices: spaced as
	// evenly as possible across [0, n) so multiple workers get a mix.
	maliciousIdx := make(map[int]struct{}, fraudCount)
	if fraudCount > 0 {
		step := float64(n) / float64(fraudCount)
		for k := 0; k < fraudCount; k++ {
			i := int(float64(k) * step)
			if i >= n {
				i = n - 1
			}
			// In the unlikely case of collision, walk forward.
			for {
				if _, taken := maliciousIdx[i]; !taken {
					maliciousIdx[i] = struct{}{}
					break
				}
				i = (i + 1) % n
			}
		}
	}

	honestSet := make(map[types.NodeID]struct{})
	maliciousSet := make(map[types.NodeID]struct{})

	for i := 0; i < n; i++ {
		worker := workers[i%len(workers)]
		jobID := types.JobID(fmt.Sprintf("mixed-%d", i))
		j := types.Job{
			ID:        jobID,
			Category:  types.JobEmbedding,
			Model:     "BGE-M3",
			Precision: types.PrecisionFP16,
			Payload:   []byte(fmt.Sprintf("payload-%d", i)),
			Value:     1 * types.USDC,
			OfferedAt: time.Now(),
			Publisher: publisher,
			Worker:    worker,
		}
		jobs = append(jobs, j)

		if _, isMalicious := maliciousIdx[i]; isMalicious {
			overrides[jobID] = badOutcomeFor(j, 0.9)
			maliciousSet[worker] = struct{}{}
		} else {
			honestSet[worker] = struct{}{}
		}
	}

	honest := make([]types.NodeID, 0, len(honestSet))
	for w := range honestSet {
		honest = append(honest, w)
	}
	malicious := make([]types.NodeID, 0, len(maliciousSet))
	for w := range maliciousSet {
		malicious = append(malicious, w)
	}

	return Scenario{
		Jobs:             jobs,
		ExpectedPasses:   n - fraudCount,
		ExpectedSlashes:  fraudCount,
		AuditOverrides:   overrides,
		HonestWorkers:    honest,
		MaliciousWorkers: malicious,
	}
}

// InstallOnHarness copies all AuditOverrides into h.Audit.Overrides so the
// scenario's expected outcomes are honored when h.Audit is consulted.
// Existing entries with the same JobID are replaced.
func (s Scenario) InstallOnHarness(h *Harness) {
	h.Audit.mu.Lock()
	defer h.Audit.mu.Unlock()
	for jobID, oc := range s.AuditOverrides {
		h.Audit.Overrides[jobID] = oc
	}
}
