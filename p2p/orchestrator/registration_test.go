//go:build integration

// Package orchestrator integration tests for the v1.0 identity-
// registration flow.
//
// This file contains two test classes:
//
//  1. TestRegistration_EndToEnd_OnAnvil — the full v1.0 flow against a
//     locally-spawned Anvil instance with Part A's contracts deployed,
//     Part B's eth.* adapters wired into the orchestrator, and Part D's
//     anvil bring-up helpers. Until those parts land, the test is
//     guarded by t.Skip with an explicit dependency list so the gate is
//     visible (rather than silently passing).
//
//  2. TestRegistration_EndToEnd_InMemory — the same scenario shape run
//     against the StubLedger / StubAudit / StubFederation from
//     testharness. This runs today and locks in the lifecycle behavior
//     the chain-backed test will assert later: a new node deposits stake,
//     submits a JobIdentityRegistration job with HonestMock provider,
//     audit passes, donation credit lands, then the same node takes a
//     paid embedding job and gets settled.
//
// Build tag: integration. Run with `go test -tags integration ./p2p/orchestrator/...`.

package orchestrator

import (
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/providers"
	"github.com/sirus20x6/adamaton-core/p2p/testharness"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

// TestRegistration_EndToEnd_OnAnvil is the v1.0 end-to-end gate. It
// requires:
//
//   - Part A: core/contracts/script/{Deploy,BootstrapGenesis}.s.sol +
//     compiled ABIs at core/contracts/abi/*.json.
//   - Part B: core/p2p/eth/{client,ledger_eth,federation_eth,audit_eth}.go
//     with the eth.NewLedger / NewFederation / NewAuditPoster constructors.
//   - Part D: a testharness/anvil helper (Spawn, Deploy, Bootstrap) that
//     brings up Anvil, runs the deploy script, and seeds the founder.
//
// Until those land, this test is skipped with the dependency list so the
// reason is visible in CI output.
func TestRegistration_EndToEnd_OnAnvil(t *testing.T) {
	t.Skip("requires Part A (contracts + scripts), Part B (eth adapters), Part D (anvil helpers) — none committed yet on this branch")

	// Sketch of what the test will do once dependencies land:
	//
	//   1. anvil := testharness.SpawnAnvil(t)
	//   2. addrs := testharness.DeployContracts(t, anvil.RPC, deployerKey)
	//   3. testharness.BootstrapGenesis(t, anvil.RPC, deployerKey, addrs,
	//          genesisParams{premineEarnedScore:100, premineDonatedWei:1e18, ...})
	//   4. client, _ := eth.NewClient(ctx, anvil.RPC, anvil.ChainID, addrs)
	//   5. ledger := eth.NewLedger(client)
	//   6. fed := eth.NewFederation(client)
	//   7. audit := audit.NewEngine(); audit.SetOnchainPoster(eth.NewAuditPoster(client))
	//   8. provider := providers.NewBGEHonest(providers.BGEHonestConfig{}) (or HonestMock for headless CI)
	//   9. orc := &Orchestrator{Ledger: ledger, Audit: audit, Federation: fed, Provider: provider, Config: DefaultConfig()}
	//
	//  10. newNode := generateKey(t); fundFromFounder(t, anvil.RPC, newNode, 0.1ETH)
	//  11. ledger.DepositStakeAs(newNode, 0.01ETH) // donation amount
	//  12. job := regJob("reg-anvil-1", newNode, 0.01ETH)
	//  13. out, err := orc.Submit(job)
	//      assert err == nil
	//      assert out.IdentityMinted == true
	//      assert eth.Registry.IsMinted(newNode) on-chain
	//      assert eth.Federation.GetReputation(newNode).DonatedVerified == 0.01ETH-in-wei
	//
	//  14. paidJob := pubWorkerJob("paid-anvil-1", founder, newNode, 0.001ETH)
	//  15. out2, err := orc.Submit(paidJob)
	//      assert err == nil
	//      assert out2.SlashFraction == 0
	//      assert ledger.GetStake(newNode).Available grew by ~0.001ETH-tax-in-wei
}

// TestRegistration_EndToEnd_InMemory runs the same scenario against the
// in-memory stubs. This locks in the lifecycle the chain-backed test will
// re-assert against on Anvil later.
func TestRegistration_EndToEnd_InMemory(t *testing.T) {
	ledger := testharness.NewStubLedger()
	audit := testharness.NewStubAudit(true /* PassByDefault */)
	federation := testharness.NewStubFederation()

	// Honest provider so the audit (which doesn't actually compare in the
	// stub, just returns goodOutcomeFor) reports a clean pass.
	provider := providers.NewHonestMock(types.PrecisionFP16)

	orc := &Orchestrator{
		Ledger:     ledger,
		Audit:      audit,
		Federation: federation,
		Provider:   provider,
		Config: OrchestratorConfig{
			StakeMultiplier: map[types.JobCategory]float64{
				types.JobEmbedding:            10.0,
				types.JobRerank:               10.0,
				types.JobIdentityRegistration: 1.0,
			},
			HighValueAuditThreshold: 100 * types.USDC,
		},
	}

	const newNode = types.NodeID("integration-new-node")
	const donation = 10 * types.USDC

	// 1. New node deposits the donation amount.
	if err := ledger.DepositStakeAs(newNode, donation); err != nil {
		t.Fatalf("DepositStake: %v", err)
	}

	// 2. Submit identity-registration job.
	regJ := types.Job{
		ID:        "integration-reg",
		Category:  types.JobIdentityRegistration,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP16,
		Payload:   []byte("registration-blob"),
		Value:     donation,
		OfferedAt: time.Now(),
		Publisher: newNode,
		Worker:    newNode,
	}
	regOut, err := orc.Submit(regJ)
	if err != nil {
		t.Fatalf("registration Submit: %v", err)
	}
	if !regOut.IdentityMinted {
		t.Fatalf("expected IdentityMinted=true after honest registration; got %+v", regOut)
	}

	// 3. After clean registration: donation stake returned, donation
	//    credit recorded against the node's reputation.
	stake, _ := ledger.GetStake(newNode)
	if stake.Available != donation {
		t.Errorf("registered node's available stake: want %d (donation returned), got %d",
			donation, stake.Available)
	}
	if len(stake.Locked) != 0 {
		t.Errorf("registered node should have no locked stake; got %+v", stake.Locked)
	}
	rep, _ := federation.GetReputation(newNode)
	if rep.DonatedVerified != donation {
		t.Errorf("DonatedVerified: want %d, got %d", donation, rep.DonatedVerified)
	}

	// 4. Now the node can take a paid job. Use a small job whose value
	//    fits under the solo reputation cap of 100 (USDC-equivalent).
	//    Top up the worker's stake to cover the 10× lock requirement on
	//    a 5 USDC job (= 50 USDC lock).
	if err := ledger.DepositStakeAs(newNode, 50*types.USDC); err != nil {
		t.Fatalf("DepositStake for paid job lock: %v", err)
	}
	const publisher = types.NodeID("integration-publisher")
	const jobValue = 5 * types.USDC
	paidJ := types.Job{
		ID:        "integration-paid",
		Category:  types.JobEmbedding,
		Model:     "BGE-M3",
		Precision: types.PrecisionFP16,
		Payload:   []byte("embed-me"),
		Value:     jobValue,
		OfferedAt: time.Now(),
		Publisher: publisher,
		Worker:    newNode,
	}
	paidOut, err := orc.Submit(paidJ)
	if err != nil {
		t.Fatalf("paid Submit: %v", err)
	}
	if paidOut.SlashFraction != 0 {
		t.Errorf("paid job SlashFraction: want 0, got %v", paidOut.SlashFraction)
	}
	if paidOut.PaidToWorker <= 0 {
		t.Errorf("PaidToWorker: want >0, got %d", paidOut.PaidToWorker)
	}

	// Confirm telemetry shape: both lifecycle paths emitted their
	// expected events.
	events := federation.DrainEvents()
	gotKinds := map[string]bool{}
	for _, e := range events {
		gotKinds[e.Kind] = true
	}
	for _, want := range []string{"identity_minted", "job_settled"} {
		if !gotKinds[want] {
			t.Errorf("missing telemetry event: %q (got %v)", want, gotKinds)
		}
	}

	// Static interface check: confirm the stubs satisfy the extended
	// interfaces (catches drift between iface and stub implementations
	// at build time, but the runtime assert here is a friendly
	// double-check).
	var _ iface.LedgerEngine = ledger
	var _ iface.AuditEngine = audit
	var _ iface.FederationEngine = federation
}
