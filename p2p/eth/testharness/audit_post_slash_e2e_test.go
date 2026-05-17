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

// TestE2E_AuditPost_SlashPath is the slash-path counterpart to
// TestE2E_AuditPost_HappyPath. Same scaffolding (Anvil → Deploy →
// BootstrapGenesis → grant VERIFIER_ROLE → engine wiring), but the
// JobReceipt's serialized embedding does NOT match what the
// MockRefComputer returns. The worker claims vecBad (sign-flipped
// vecRef), so cosine similarity is -1.0 — well below the embedding
// threshold — and classifyResult emits pass=false with severity > 0.
// The on-chain Audit storage slot must reflect the same: posted,
// pass=false, severityBps > 0, similarityBps < 5000.
func TestE2E_AuditPost_SlashPath(t *testing.T) {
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

	// Grant VERIFIER_ROLE so postOutcome's hasRole check passes.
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

	// Engine + signer + signing domain bound to this Audit address.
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

	// vecRef is the "honest" answer the MockRefComputer returns. vecBad is
	// what the worker claims to have produced — sign-flipped element-wise so
	// cosine(vecBad, vecRef) = -1.0, deep into severity-saturated territory.
	vecRef := make([]float32, 8)
	vecBad := make([]float32, 8)
	for i := range vecRef {
		vecRef[i] = float32(i+1) / 10.0
		vecBad[i] = -vecRef[i]
	}
	engine.SetReferenceComputer(&audit.MockRefComputer{EmbeddingValue: vecRef})

	workerAddr := common.HexToAddress(a.Accounts.Workers[0].Address)
	workerNodeID := types.NodeID(strings.ToLower(workerAddr.Hex()))

	jobID := types.JobID("job-e2e-audit-slash-1")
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
		Output: audit.SerializeEmbedding(vecBad),
	}

	outcome, err := engine.ForceAudit(job, receipt)
	if err != nil {
		t.Fatalf("ForceAudit: %v", err)
	}
	if outcome.Pass {
		t.Fatalf("expected slash-path Pass=false, got outcome=%+v", outcome)
	}
	if outcome.Severity <= 0 {
		t.Fatalf("expected Severity > 0, got %v (outcome=%+v)", outcome.Severity, outcome)
	}

	// On-chain assertion: the posted outcome must reflect a real slash.
	jobID32 := jobIDToBytes32(jobID)
	stored, err := auditContract.Outcomes(&bind.CallOpts{Context: ctx}, jobID32)
	if err != nil {
		t.Fatalf("Audit.Outcomes: %v", err)
	}
	if stored.PostedAt == 0 {
		t.Fatalf("on-chain outcome not posted: %+v", stored)
	}
	if stored.Pass {
		t.Errorf("on-chain pass = true, want false")
	}
	if stored.SeverityBps == 0 {
		t.Errorf("on-chain severityBps = 0, want > 0 (slash path)")
	}
	if stored.SimilarityBps >= 5000 {
		t.Errorf("on-chain similarityBps = %d, want < 5000 (poor match)", stored.SimilarityBps)
	}
}
