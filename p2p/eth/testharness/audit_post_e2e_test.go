package testharness_test

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/audit"
	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestE2E_AuditPost_HappyPath drives a real audit through the in-memory
// audit engine with eth.NewAuditPoster + eth.NewAuditSigner wired in, and
// asserts that the on-chain Audit contract recorded the same outcome with
// pass=true and similarity ≈ 1.0 (clean reference-match path).
//
// This is the Phase 5 proof that Parts A (contracts), B (eth adapter),
// and the audit engine compose end-to-end across the on-chain boundary.
func TestE2E_AuditPost_HappyPath(t *testing.T) {
	a := testharness.StartAnvil(t, testharness.DefaultOpts())
	if err := a.Deploy(t); err != nil {
		t.Fatalf("deploy: %v", err)
	}
	if t.Skipped() {
		return
	}
	if err := a.BootstrapGenesis(t, testharness.DefaultGenesis()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if t.Skipped() {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client, err := a.Client(ctx)
	if err != nil {
		t.Fatalf("anvil client: %v", err)
	}
	signer, err := a.FounderSigner()
	if err != nil {
		t.Fatalf("founder signer: %v", err)
	}

	// Decode the founder's private key into an ecdsa.PrivateKey so the audit
	// engine can sign outcomes with it. The same key is the verifier identity
	// (audit and verifier are co-located on a single-node Anvil deploy).
	verifierKey, err := crypto.HexToECDSA(strings.TrimPrefix(a.Accounts.Founder.PrivateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("decode founder key: %v", err)
	}
	verifierAddr := crypto.PubkeyToAddress(verifierKey.PublicKey)
	if verifierAddr != common.HexToAddress(a.Accounts.Founder.Address) {
		t.Fatalf("verifier address mismatch: derived %s, want %s", verifierAddr.Hex(), a.Accounts.Founder.Address)
	}

	// As DEFAULT_ADMIN_ROLE holder (safe = founder on Anvil), grant
	// VERIFIER_ROLE to the founder address so postOutcome's hasRole check
	// passes. Without this the contract reverts VerifierMissingRole.
	auditContract, err := client.Audit()
	if err != nil {
		t.Fatalf("bind Audit: %v", err)
	}
	verifierRole, err := auditContract.VERIFIERROLE(&bind.CallOpts{Context: ctx})
	if err != nil {
		t.Fatalf("Audit.VERIFIER_ROLE: %v", err)
	}
	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		t.Fatalf("transact opts: %v", err)
	}
	tx, err := auditContract.GrantRole(opts, verifierRole, verifierAddr)
	if err != nil {
		t.Fatalf("grantRole: %v", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), tx); err != nil {
		t.Fatalf("wait grantRole: %v", err)
	}

	// Build the audit engine with the verifier key, an eth-compatible signer
	// (v ∈ {27,28}), and the on-chain Audit address baked into the digest
	// domain. The signing domain is what binds the off-chain signature to
	// this specific deployment — recovery on a different contract would
	// fail SignerMismatch.
	chainID := big.NewInt(a.ChainID)
	auditAddrBytes := [20]byte(a.Contracts.Audit)
	engine := audit.NewEngineWithSeed(42,
		audit.WithVerifierKey(verifierKey),
		audit.WithSigner(eth.NewAuditSigner(verifierKey)),
		audit.WithSigningDomain(chainID, auditAddrBytes),
	)
	engine.SetOnchainPoster(eth.NewAuditPoster(client, signer))

	verifierNodeID := types.NodeID(strings.ToLower(verifierAddr.Hex()))
	if err := engine.RegisterVerifier(verifierNodeID, 1, ""); err != nil {
		t.Fatalf("RegisterVerifier: %v", err)
	}

	// Deterministic reference vector; the JobReceipt encodes the same bytes so
	// the audit similarity is 1.0 and the outcome is a clean pass.
	vec := make([]float32, 8)
	for i := range vec {
		vec[i] = float32(i+1) / 10.0
	}
	engine.SetReferenceComputer(&audit.MockRefComputer{EmbeddingValue: vec})

	// Worker is a freely-chosen address (Anvil account #1). NodeID must be a
	// hex address string because outcomeDigest parses it via parseHexAddress.
	workerAddr := common.HexToAddress(a.Accounts.Workers[0].Address)
	workerNodeID := types.NodeID(strings.ToLower(workerAddr.Hex()))

	jobID := types.JobID("job-e2e-audit-happy-1")
	job := types.Job{
		ID:        jobID,
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP32,
		Payload:   []byte("hello, audit"),
		Worker:    workerNodeID,
	}
	receipt := types.JobReceipt{
		JobID:  jobID,
		Worker: workerNodeID,
		Output: audit.SerializeEmbedding(vec),
	}

	outcome, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if !outcome.Pass {
		t.Fatalf("local audit failed: outcome=%+v", outcome)
	}
	if outcome.Similarity < 0.999 {
		t.Errorf("similarity = %v, want ≥ 0.999", outcome.Similarity)
	}

	// On-chain assertion: Audit.outcomes[jobID32] must reflect what we just
	// posted. tryPostOutcome is synchronous (it waits for tx receipt), so by
	// the time ForceAudit returns the storage slot is already populated.
	jobID32 := jobIDToBytes32(jobID)
	stored, err := auditContract.Outcomes(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Audit.Outcomes: %v", err)
	}
	if stored.PostedAt == 0 {
		t.Fatalf("on-chain outcome not posted: %+v", stored)
	}
	if stored.Worker != workerAddr {
		t.Errorf("on-chain worker = %s, want %s", stored.Worker.Hex(), workerAddr.Hex())
	}
	if !stored.Pass {
		t.Errorf("on-chain pass = false, want true")
	}
	if stored.SimilarityBps < 9990 {
		t.Errorf("on-chain similarityBps = %d, want ≥ 9990", stored.SimilarityBps)
	}
	if stored.SeverityBps != 0 {
		t.Errorf("on-chain severityBps = %d, want 0 (clean pass)", stored.SeverityBps)
	}
	if stored.FinalizesAt <= stored.PostedAt {
		t.Errorf("finalizesAt %d must be after postedAt %d (24h dispute window)", stored.FinalizesAt, stored.PostedAt)
	}
}

// jobIDToBytes32 mirrors p2p/eth.jobIDToBytes32 (unexported there). Both must
// agree byte-for-byte or Outcomes lookup misses.
func jobIDToBytes32(id types.JobID) [32]byte {
	var out [32]byte
	h := crypto.Keccak256Hash([]byte(string(id)))
	copy(out[:], h[:32])
	return out
}
