// onchain_test.go — v1.0 OnchainPoster wiring tests.
//
// The audit engine remains the authoritative source of outcomes; the
// on-chain post is a write-through cache. These tests assert the three
// behaviours of the wiring path:
//
//   - HappyPath: poster + key configured → PostOutcome is called exactly
//     once per audit with the verifier address derived from the key.
//   - NoKeySkip: poster set without verifier key → audit succeeds, a
//     telemetry warning is emitted, PostOutcome is NOT called.
//   - PosterError: poster returns an error → audit still passes locally,
//     telemetry records the failure, no panic.
//
// The audit pipeline itself is exercised end-to-end via the existing
// MockRefComputer + an honest worker receipt; the engine seed is fixed
// for reproducibility.

package audit

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// stubPoster is a test double for iface.OnchainPoster that records every
// call. The optional Err field forces PostOutcome to return that error
// instead of nil (used by TestOnchainPoster_ErrorIsLogged).
type stubPoster struct {
	mu    sync.Mutex
	calls []stubPostCall
	Err   error
}

type stubPostCall struct {
	Outcome    types.AuditOutcome
	Verifiers  []types.NodeID
	Signatures [][]byte
}

func (p *stubPoster) PostOutcome(
	_ context.Context,
	outcome types.AuditOutcome,
	verifiers []types.NodeID,
	sigs [][]byte,
) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls = append(p.calls, stubPostCall{
		Outcome:    outcome,
		Verifiers:  append([]types.NodeID(nil), verifiers...),
		Signatures: append([][]byte(nil), sigs...),
	})
	if p.Err != nil {
		return nil, p.Err
	}
	return []byte{0xde, 0xad, 0xbe, 0xef}, nil
}

func (p *stubPoster) Calls() []stubPostCall {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]stubPostCall, len(p.calls))
	copy(out, p.calls)
	return out
}

// warnSink records every warnFn invocation so tests can assert the
// "no key" and "poster error" telemetry messages without poking stdout.
type warnSink struct {
	mu       sync.Mutex
	messages []string
}

func (s *warnSink) Record(format string, args ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Defer formatting until inspection — keeps the assertion ergonomic
	// for both substring matches and exact-shape checks.
	s.messages = append(s.messages, format)
	_ = args
}

func (s *warnSink) Messages() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.messages))
	copy(out, s.messages)
	return out
}

// honestEmbeddingPair constructs a Job + Receipt whose serialized
// embedding matches the MockRefComputer's reference — drives the audit
// through performAudit's full path with pass=true.
func honestEmbeddingPair(t *testing.T, jobID types.JobID, worker types.NodeID, vec []float32) (types.Job, types.JobReceipt) {
	t.Helper()
	output := SerializeEmbedding(vec)
	job := types.Job{
		ID:        jobID,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP16,
		Worker:    worker,
		Value:     1 * types.USDC,
	}
	receipt := types.JobReceipt{
		JobID:  jobID,
		Worker: worker,
		Output: output,
		DoneAt: time.Now(),
	}
	return job, receipt
}

// genTestKey returns a fresh P-256 ECDSA key. We use P-256 (not
// secp256k1) because stdlib doesn't ship the latter and pulling btcec
// into this test only proves the wiring — Audit.sol verification is
// the integration test's job (Part D).
func genTestKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate test key: %v", err)
	}
	return k
}

// TestOnchainPoster_HappyPath drives a full audit with the poster, key,
// and signing domain wired. Asserts PostOutcome was called once, with
// the same JobID the local audit recorded, exactly one verifier
// (derived from the key), and one non-empty signature.
func TestOnchainPoster_HappyPath(t *testing.T) {
	t.Parallel()

	poster := &stubPoster{}
	sink := &warnSink{}
	key := genTestKey(t)
	chainID := big.NewInt(84532) // Base Sepolia, illustrative
	var addr [20]byte
	for i := range addr {
		addr[i] = byte(i + 1)
	}

	e := NewEngineWithSeed(testSeed,
		WithVerifierKey(key),
		WithSigningDomain(chainID, addr),
		withWarnFn(sink.Record),
	)
	e.SetOnchainPoster(poster)

	if err := e.RegisterVerifier("verifier-1", 10, "pool-a"); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}
	vec := makeVector(8, 1)
	e.SetReferenceComputer(&MockRefComputer{EmbeddingValue: vec})

	job, receipt := honestEmbeddingPair(t, "job-onchain-happy", "worker-x", vec)
	outcome, err := e.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if !outcome.Pass {
		t.Fatalf("expected outcome.Pass=true, got %+v", outcome)
	}

	calls := poster.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected exactly one PostOutcome call, got %d", len(calls))
	}
	got := calls[0]
	if got.Outcome.JobID != outcome.JobID {
		t.Errorf("post.JobID=%q want %q", got.Outcome.JobID, outcome.JobID)
	}
	if len(got.Verifiers) != 1 {
		t.Fatalf("expected exactly one verifier, got %d", len(got.Verifiers))
	}
	expectedVerifier := types.NodeID(hexAddress(ethAddressFromPublicKey(&key.PublicKey)))
	if got.Verifiers[0] != expectedVerifier {
		t.Errorf("verifier id %q want %q", got.Verifiers[0], expectedVerifier)
	}
	if len(got.Signatures) != 1 || len(got.Signatures[0]) == 0 {
		t.Errorf("expected one non-empty signature, got %#v", got.Signatures)
	}
	if msgs := sink.Messages(); len(msgs) != 0 {
		t.Errorf("expected no warnings on happy path, got %v", msgs)
	}
}

// TestOnchainPoster_NoKeySkipsWithWarning configures the poster but
// omits the verifier key. The audit must still succeed locally; the
// poster must NOT be invoked; a single warning must be recorded that
// names the JobID so operators can correlate it.
func TestOnchainPoster_NoKeySkipsWithWarning(t *testing.T) {
	t.Parallel()

	poster := &stubPoster{}
	sink := &warnSink{}

	e := NewEngineWithSeed(testSeed, withWarnFn(sink.Record))
	e.SetOnchainPoster(poster)

	if err := e.RegisterVerifier("verifier-1", 10, "pool-a"); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}
	vec := makeVector(8, 2)
	e.SetReferenceComputer(&MockRefComputer{EmbeddingValue: vec})

	job, receipt := honestEmbeddingPair(t, "job-nokey", "worker-x", vec)
	outcome, err := e.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if !outcome.Pass {
		t.Fatalf("expected local outcome.Pass=true even with no verifier key, got %+v", outcome)
	}
	if calls := poster.Calls(); len(calls) != 0 {
		t.Fatalf("expected zero PostOutcome calls, got %d (%+v)", len(calls), calls)
	}
	msgs := sink.Messages()
	if len(msgs) == 0 {
		t.Fatalf("expected one warning about missing verifier key, got none")
	}
	// First message must be the no-key warning. The format string carries
	// the marker; the JobID is rendered in via fmt.Printf at runtime so
	// we assert on the format-string substring instead.
	if !contains(msgs[0], "verifier key not configured") {
		t.Errorf("warning %q does not match no-key shape", msgs[0])
	}
}

// TestOnchainPoster_PosterErrorIsBestEffort sets up a poster that
// errors. The audit must still return cleanly, the local outcome must
// be recorded as if no poster were wired, and the error must be
// surfaced via the warnFn telemetry channel.
func TestOnchainPoster_PosterErrorIsBestEffort(t *testing.T) {
	t.Parallel()

	posterErr := errors.New("rpc unreachable")
	poster := &stubPoster{Err: posterErr}
	sink := &warnSink{}
	key := genTestKey(t)

	e := NewEngineWithSeed(testSeed,
		WithVerifierKey(key),
		WithSigningDomain(big.NewInt(31337), [20]byte{}),
		withWarnFn(sink.Record),
	)
	e.SetOnchainPoster(poster)

	if err := e.RegisterVerifier("verifier-1", 10, "pool-a"); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}
	vec := makeVector(8, 3)
	e.SetReferenceComputer(&MockRefComputer{EmbeddingValue: vec})

	job, receipt := honestEmbeddingPair(t, "job-rpcfail", "worker-x", vec)
	outcome, err := e.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit returned error: %v", err)
	}
	if !outcome.Pass {
		t.Fatalf("expected local outcome.Pass=true despite poster failure, got %+v", outcome)
	}

	calls := poster.Calls()
	if len(calls) != 1 {
		t.Fatalf("expected exactly one PostOutcome call before error, got %d", len(calls))
	}

	msgs := sink.Messages()
	if len(msgs) == 0 {
		t.Fatalf("expected one warning about post failure, got none")
	}
	if !contains(msgs[len(msgs)-1], "posting outcome") {
		t.Errorf("expected last warning to mention 'posting outcome', got %q", msgs[len(msgs)-1])
	}
}

// TestOnchainPoster_NotSet_IsNoOp asserts that the default engine (no
// poster wired) never invokes any on-chain plumbing — covers the
// regression risk that a future refactor accidentally makes the path
// mandatory.
func TestOnchainPoster_NotSet_IsNoOp(t *testing.T) {
	t.Parallel()

	sink := &warnSink{}
	e := NewEngineWithSeed(testSeed, withWarnFn(sink.Record))

	if err := e.RegisterVerifier("verifier-1", 10, "pool-a"); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}
	vec := makeVector(8, 4)
	e.SetReferenceComputer(&MockRefComputer{EmbeddingValue: vec})

	job, receipt := honestEmbeddingPair(t, "job-noposter", "worker-x", vec)
	if _, err := e.ForceAudit(job, receipt); err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if msgs := sink.Messages(); len(msgs) != 0 {
		t.Errorf("expected zero warnings when no poster is wired, got %v", msgs)
	}
}

// TestOnchainPoster_NoSigningDomainSkips covers the third
// configuration-error path: poster + key set but domain absent. The
// signature would be unverifiable on-chain (the contract recomputes the
// digest with the live chainID + its own address) so the engine refuses
// to post and emits a telemetry warning.
func TestOnchainPoster_NoSigningDomainSkips(t *testing.T) {
	t.Parallel()

	poster := &stubPoster{}
	sink := &warnSink{}
	key := genTestKey(t)

	e := NewEngineWithSeed(testSeed,
		WithVerifierKey(key),
		withWarnFn(sink.Record),
	)
	e.SetOnchainPoster(poster)

	if err := e.RegisterVerifier("verifier-1", 10, "pool-a"); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}
	vec := makeVector(8, 5)
	e.SetReferenceComputer(&MockRefComputer{EmbeddingValue: vec})

	job, receipt := honestEmbeddingPair(t, "job-nodomain", "worker-x", vec)
	if _, err := e.ForceAudit(job, receipt); err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if calls := poster.Calls(); len(calls) != 0 {
		t.Fatalf("expected zero PostOutcome calls without signing domain, got %d", len(calls))
	}
	msgs := sink.Messages()
	if len(msgs) == 0 || !contains(msgs[0], "signing domain not configured") {
		t.Errorf("expected signing-domain warning, got %v", msgs)
	}
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
