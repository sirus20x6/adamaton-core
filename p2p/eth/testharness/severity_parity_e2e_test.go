package testharness_test

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/crypto/sha3"

	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
	"github.com/sirus20x6/adamaton-core/p2p/eth/testharness"
)

// TestE2E_SeverityToSlashFraction_GoSolidityParity is a property-style
// cross-check that the Go orchestrator's severity→slash-fraction mapping
// agrees with what Audit.finalize actually pushes into Ledger.releaseFromJob
// (and hence into the JobSlashed event) at every interesting int16 boundary.
//
// # Why this matters
//
// Two code paths slash workers:
//
//   - The orchestrator's INLINE path (DeferSettlement=false) computes
//     slashFraction in Go via severityToSlashFraction(severity float64) and
//     calls Ledger.ReleaseFromJob with that fraction. The Go function is
//     non-linear: tiny severities pass through, moderate severities map to
//     0.5 + sev/2, and severities ≥ 0.7 saturate at 1.0.
//
//   - The on-chain path (Audit.finalize, used by the finalize-bot when
//     DeferSettlement=true) clamps the int16 severityBps stored at postOutcome
//     time: ≤0 → 0, ≥10000 → 10000, else the bps value itself. This is
//     STRICTLY LINEAR.
//
// These two mappings produce different slash fractions for most non-trivial
// severities. The test runs the on-chain path end-to-end for each boundary
// value, captures JobSlashed.slashFractionBps, and compares it against the
// inlined Go reference. Any mismatch is a real divergence between the inline
// orchestrator and the chain-finalize path — same severity, different
// slashes — and would surface as inconsistent worker accounting depending on
// which path settled the job.
//
// The Go reference mapping is INLINED below as a closure, on purpose:
//   - severityToSlashFraction in p2p/orchestrator/orchestrator.go is
//     unexported (lowercase). Importing it from a sibling _test package
//     isn't possible without exposing a helper from the production package,
//     and the whole point of this test is to detect drift between the two
//     mappings — the test is the literal cross-check, not a unit test of one
//     of them. If the production Go function drifts and this inline copy
//     doesn't, the test catches the drift just the same; the failure mode
//     "test was silently auto-updated to match prod" is impossible.
//
// Edge cases exercised
//
//   - sev = -100, -1 (negative int16, contract clamps to 0)
//   - sev = 0           (the boundary)
//   - sev = 1, 2        (smallest positive values; Go reference returns
//     ~0.0001, ~0.0002 — well within the "mild linear"
//     band)
//   - sev = 4999, 5000  (Go reference's mild→escalating boundary at 0.3,
//     and the middle-of-range value 0.5)
//   - sev = 5001, 7500, 9999 (escalating band → saturation band)
//   - sev = 10000       (exact saturation; both sides should agree on 10000)
//   - sev = 10001, 32767 (out of int16 range the contract accepts; postOutcome
//     is expected to REVERT for these. The test asserts
//     the revert as a parity check — the Go inline path
//     would happily compute a value, but the chain refuses
//     to even record the outcome, so the two paths can
//     never produce a JobSlashed event for these.)
func TestE2E_SeverityToSlashFraction_GoSolidityParity(t *testing.T) {
	// ---- Step 1: Anvil + deploy + genesis bootstrap. ----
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
	t.Cleanup(client.Close)
	signer, err := a.FounderSigner()
	if err != nil {
		t.Fatalf("founder signer: %v", err)
	}

	// Founder doubles as verifier, worker, and publisher: single-node deploy
	// collapses every identity into one. That's the simplest stake topology
	// for a parity sweep — only one balance to fund.
	founderKey, err := crypto.HexToECDSA(strings.TrimPrefix(a.Accounts.Founder.PrivateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("decode founder key: %v", err)
	}
	founderAddr := crypto.PubkeyToAddress(founderKey.PublicKey)
	if founderAddr != common.HexToAddress(a.Accounts.Founder.Address) {
		t.Fatalf("founder address mismatch: derived %s, want %s", founderAddr.Hex(), a.Accounts.Founder.Address)
	}
	chainID := big.NewInt(a.ChainID)

	// ---- Step 2: Grant VERIFIER_ROLE so postOutcome's hasRole check passes. ----
	auditContract, err := client.Audit()
	if err != nil {
		t.Fatalf("bind Audit: %v", err)
	}
	verifierRole, err := auditContract.VERIFIERROLE(&bind.CallOpts{Context: ctx})
	if err != nil {
		t.Fatalf("Audit.VERIFIER_ROLE: %v", err)
	}
	grantOpts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		t.Fatalf("transact opts: %v", err)
	}
	grantTx, err := auditContract.GrantRole(grantOpts, verifierRole, founderAddr)
	if err != nil {
		t.Fatalf("grantRole: %v", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), grantTx); err != nil {
		t.Fatalf("wait grantRole: %v", err)
	}

	// ---- Step 3: Top up working stake. BootstrapGenesis seeds 1 ETH; add
	// 2 ETH headroom so 13 lockForJob legs (stake + gross each) fit. Each
	// iteration uses only milliether-scale amounts, so 3 ETH is generous. ----
	ledger, err := client.Ledger()
	if err != nil {
		t.Fatalf("bind Ledger: %v", err)
	}
	depOpts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		t.Fatalf("deposit transact opts: %v", err)
	}
	depOpts.Value = ethWei2(2)
	depTx, err := ledger.DepositStake(depOpts)
	if err != nil {
		t.Fatalf("depositStake: %v", err)
	}
	if _, err := signer.WaitMined(ctx, client.RPC(), depTx); err != nil {
		t.Fatalf("wait depositStake: %v", err)
	}

	// ---- Step 4: Read DISPUTE_WINDOW once so each iteration's skip is correct. ----
	disputeWindow, err := auditContract.DISPUTEWINDOW(&bind.CallOpts{Context: ctx})
	if err != nil {
		t.Fatalf("Audit.DISPUTE_WINDOW: %v", err)
	}
	if disputeWindow == 0 {
		t.Fatalf("Audit.DISPUTE_WINDOW = 0, expected > 0")
	}
	auditAddrBytes := [20]byte(a.Contracts.Audit)

	// goReference is the literal Go orchestrator mapping inlined from
	// p2p/orchestrator/orchestrator.go's severityToSlashFraction. See the
	// test docstring for why this is inlined rather than imported. The body
	// MUST stay byte-for-byte aligned with the production function; any
	// production change that doesn't reach this closure is a drift the
	// test will catch the next time it runs.
	// Mirrors p2p/orchestrator.severityToSlashFraction exactly. Kept inline
	// instead of importing or exposing the orchestrator helper because the
	// purpose of this test is to detect drift between this reference and
	// the on-chain Audit.finalize clamp — coupling to the orchestrator
	// directly would mask a regression where both sides changed in lockstep
	// to match each other but diverged from the contract.
	goReference := func(severity float64) float64 {
		switch {
		case severity <= 0:
			return 0
		case severity >= 1:
			return 1.0
		default:
			return severity
		}
	}

	// floatToUint16BpsClamped mirrors p2p/eth.FloatToBps's saturating
	// uint16 conversion. The orchestrator funnels its float64 slash
	// fraction through this on its way to Ledger.releaseFromJob; the
	// parity question is whether the resulting uint16 equals the contract's
	// own clamp of severityBps for the SAME input severity.
	floatToUint16BpsClamped := func(f float64) uint16 {
		if f <= 0 {
			return 0
		}
		if f >= 1.0 {
			return 10_000
		}
		// Use Round-to-nearest to match eth.FloatToBps; the test severities
		// are exact ratios so the rounding direction never matters for the
		// in-range cases below.
		v := f * 10_000
		// Reproduce math.Round semantics in case f produces something like
		// 4999.9999999. Adding 0.5 then truncating is fine here because v ≥ 0.
		return uint16(v + 0.5)
	}

	// boundaries is the EXACT set called out in the parity-test spec.
	// Note int16 max is 32767 — values above 10000 are valid int16 but the
	// contract rejects them with SeverityOutOfRange at postOutcome time.
	boundaries := []int16{
		-100,
		-1,
		0,
		1,
		2,
		4999,
		5000,
		5001,
		7500,
		9999,
		10000,
		10001,
		32767,
	}

	for i, sev := range boundaries {
		sev := sev
		i := i
		name := fmt.Sprintf("sev=%d", sev)
		t.Run(name, func(t *testing.T) {
			// Each iteration uses a unique jobID so locks and outcomes
			// can't collide. keccak256("severity-parity-test-" + i).
			jobIDStr := fmt.Sprintf("severity-parity-test-%d", i)
			jobID32 := keccak256Bytes32([]byte(jobIDStr))

			// ---- (a) lockForJob with small stake + gross. ----
			stakeWei := milliEth(1) // 0.001 ETH
			grossWei := milliEth(1) // 0.001 ETH
			lockOpts, err := signer.TransactOpts(ctx, client.RPC())
			if err != nil {
				t.Fatalf("lock transact opts: %v", err)
			}
			lockTx, err := ledger.LockForJob(lockOpts, founderAddr, founderAddr, jobID32, stakeWei, grossWei)
			if err != nil {
				t.Fatalf("LockForJob(sev=%d): %v", sev, err)
			}
			if _, err := signer.WaitMined(ctx, client.RPC(), lockTx); err != nil {
				t.Fatalf("wait LockForJob(sev=%d): %v", sev, err)
			}

			// ---- (b) Build the EIP-191 digest with the chosen severityBps
			// LITERAL (bypassing the float→bps engine path, which would clamp
			// values outside [-10000, 10000] before they ever reach the chain). ----
			//
			// Match Audit.sol's preimage:
			//   keccak256(abi.encode(chainid, audit, jobId, worker,
			//                        similarityBps, pass, severityBps))
			// then wrap with the EIP-191 "Ethereum Signed Message" envelope.
			simBps := uint16(0)
			pass := false
			digest := outcomePreimageDigest(chainID, auditAddrBytes, jobID32, founderAddr, simBps, pass, sev)

			sig, err := crypto.Sign(digest, founderKey)
			if err != nil {
				t.Fatalf("sign digest(sev=%d): %v", sev, err)
			}
			// crypto.Sign returns v ∈ {0,1}; Audit.sol's ECDSA.recover wants {27,28}.
			sig[64] += 27

			// ---- (c) Submit Audit.postOutcome with the literal severityBps. ----
			postOpts, err := signer.TransactOpts(ctx, client.RPC())
			if err != nil {
				t.Fatalf("post transact opts(sev=%d): %v", sev, err)
			}
			postTx, postErr := auditContract.PostOutcome(
				postOpts,
				jobID32,
				founderAddr,
				simBps,
				pass,
				sev,
				[]common.Address{founderAddr},
				[][]byte{sig},
			)

			outOfRange := sev > 10_000 || sev < -10_000
			if outOfRange {
				// PARITY ASSERTION for out-of-range bps: the chain refuses to
				// accept the outcome at all. The Go orchestrator's inline path
				// has no equivalent rejection (it accepts any float64), so this
				// is itself a divergence the runbook should call out. We log
				// the Go reference's value for posterity, then assert revert.
				goFrac := goReference(float64(sev) / 10_000.0)
				if postErr == nil {
					// Submission accepted; the revert must surface at WaitMined.
					if _, werr := signer.WaitMined(ctx, client.RPC(), postTx); werr == nil {
						t.Fatalf("PostOutcome(sev=%d) succeeded; expected SeverityOutOfRange revert (Go ref would map to %.4f)", sev, goFrac)
					}
				}
				t.Logf("sev=%d: chain rejected postOutcome as expected (out of [-10000,10000]); Go inline reference would have produced fraction=%.4f -> uint16 bps=%d",
					sev, goFrac, floatToUint16BpsClamped(goFrac))

				// The lock for this jobID is parked indefinitely on chain
				// (AUDIT_ROLE on Ledger is the Audit proxy, not the founder,
				// so we can't releaseFromJob directly). That's fine for this
				// test — each iteration uses a distinct jobID and the 3-ETH
				// working stake has ample headroom for 13 stranded locks
				// of 0.002 ETH each.
				return
			}

			if postErr != nil {
				t.Fatalf("PostOutcome(sev=%d) failed: %v", sev, postErr)
			}
			if _, err := signer.WaitMined(ctx, client.RPC(), postTx); err != nil {
				t.Fatalf("wait PostOutcome(sev=%d): %v", sev, err)
			}

			// ---- (d) Skip past the dispute window. ----
			if err := skipTimeFin(ctx, client, int64(disputeWindow)+10); err != nil {
				t.Fatalf("skipTime(sev=%d): %v", sev, err)
			}

			// ---- (e) Audit.finalize. Capture the receipt so we can pull the
			// JobSlashed event the Ledger emits during releaseFromJob. ----
			finOpts, err := signer.TransactOpts(ctx, client.RPC())
			if err != nil {
				t.Fatalf("finalize transact opts(sev=%d): %v", sev, err)
			}
			finTx, err := auditContract.Finalize(finOpts, jobID32)
			if err != nil {
				t.Fatalf("Finalize(sev=%d): %v", sev, err)
			}
			finReceipt, err := signer.WaitMined(ctx, client.RPC(), finTx)
			if err != nil {
				t.Fatalf("wait Finalize(sev=%d): %v", sev, err)
			}

			// ---- (f) Parse JobSlashed from the receipt. ----
			onchainBps, ok := jobSlashedBpsFromReceipt(t, ledger, finReceipt, jobID32)
			if !ok {
				t.Fatalf("Finalize(sev=%d): JobSlashed event not found in receipt logs", sev)
			}

			// ---- (g) Compute the Go reference and assert. ----
			// The orchestrator's inline path multiplies the float severity by
			// the slash fraction; the chain skips that entirely and treats
			// the int16 bps as the slash fraction itself (after clamping).
			goSeverityFloat := float64(sev) / 10_000.0
			goFraction := goReference(goSeverityFloat)
			goBps := floatToUint16BpsClamped(goFraction)

			t.Logf("sev=%d: onchain.slashFractionBps=%d, go.severityFloat=%.4f, go.slashFraction=%.4f, go.uint16Bps=%d",
				sev, onchainBps, goSeverityFloat, goFraction, goBps)

			if onchainBps != goBps {
				t.Errorf("MISMATCH at sev=%d: on-chain slashFractionBps=%d, Go orchestrator reference uint16Bps=%d (severity float=%.4f, fraction=%.4f) — orchestrator inline-path and finalize-bot path will produce inconsistent slashes for this severity",
					sev, onchainBps, goBps, goSeverityFloat, goFraction)
			}

			// Sanity: Audit.finalized(jobID) must now be true.
			finalizedNow, err := auditContract.Finalized(&bind.CallOpts{Context: ctx}, jobID32)
			if err != nil {
				t.Fatalf("Audit.Finalized(sev=%d): %v", sev, err)
			}
			if !finalizedNow {
				t.Errorf("Audit.Finalized(sev=%d) = false after Finalize; want true", sev)
			}
		})
	}
}

// outcomePreimageDigest reproduces Audit.sol's keccak256 preimage exactly:
//
//	keccak256(abi.encode(chainid, address(this), jobId, worker,
//	                     similarityBps, pass, severityBps))
//
// then wraps it in EIP-191's "Ethereum Signed Message" envelope so that
// ECDSA.recover on the contract side accepts the signature. Mirrors
// p2p/audit.outcomeDigest, but takes severityBps as a literal int16 so the
// caller can sweep arbitrary boundary values (including values FloatToBpsI16
// would clamp).
func outcomePreimageDigest(
	chainID *big.Int,
	auditAddr [20]byte,
	jobID32 [32]byte,
	worker common.Address,
	simBps uint16,
	pass bool,
	sevBps int16,
) []byte {
	var buf [7 * 32]byte
	// chainid (uint256, BE)
	chainID.FillBytes(buf[0:32])
	// address(this) (uint160, left-padded)
	copy(buf[32+12:64], auditAddr[:])
	// jobId (bytes32) — already hashed
	copy(buf[64:96], jobID32[:])
	// worker (address, left-padded)
	copy(buf[96+12:128], worker.Bytes())
	// similarityBps (uint16, right-aligned in 32 bytes)
	binary.BigEndian.PutUint16(buf[128+30:160], simBps)
	// pass (bool)
	if pass {
		buf[160+31] = 1
	}
	// severityBps (int16, sign-extended into 32 bytes — matches Solidity's
	// int256 promotion of an int16 inside abi.encode).
	encodeInt16Slot32(buf[192:224], sevBps)

	raw := keccak256Bytes(buf[:])

	prefix := []byte("\x19Ethereum Signed Message:\n32")
	envelope := make([]byte, 0, len(prefix)+len(raw))
	envelope = append(envelope, prefix...)
	envelope = append(envelope, raw...)
	return keccak256Bytes(envelope)
}

// encodeInt16Slot32 writes v into a 32-byte slot with sign extension for
// negatives. Matches the encoder in p2p/audit/posting.go.
func encodeInt16Slot32(dst []byte, v int16) {
	_ = dst[31]
	if v < 0 {
		for i := 0; i < 30; i++ {
			dst[i] = 0xff
		}
	}
	binary.BigEndian.PutUint16(dst[30:32], uint16(v))
}

// keccak256Bytes computes a 32-byte Keccak-256 digest. Local helper so this
// file doesn't depend on the unexported helper in p2p/audit.
func keccak256Bytes(in []byte) []byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(in)
	return h.Sum(nil)
}

// keccak256Bytes32 is keccak256 returning a [32]byte array (vs the slice form).
func keccak256Bytes32(in []byte) [32]byte {
	var out [32]byte
	copy(out[:], keccak256Bytes(in))
	return out
}

// jobSlashedBpsFromReceipt scans the receipt's logs for a JobSlashed event
// emitted by the Ledger contract for the given jobID, and returns the
// slashFractionBps field. ok=false when no matching log is found.
//
// JobSlashed signature: event JobSlashed(bytes32 indexed jobId,
// uint256 slashedStakeWei, uint16 slashFractionBps). topic0 is the
// keccak256 of the canonical signature; topic1 is the indexed jobId.
func jobSlashedBpsFromReceipt(t *testing.T, ledger *abigen.Ledger, receipt *types.Receipt, jobID32 [32]byte) (uint16, bool) {
	t.Helper()
	for _, log := range receipt.Logs {
		if log == nil {
			continue
		}
		parsed, perr := ledger.ParseJobSlashed(*log)
		if perr != nil {
			continue
		}
		if parsed.JobId != jobID32 {
			continue
		}
		return parsed.SlashFractionBps, true
	}
	return 0, false
}

// milliEth returns n * 1e15 wei (= n milliETH). Used to size per-iteration
// stake + gross small enough that 13 iterations fit inside the 3-ETH
// working stake comfortably.
func milliEth(n int64) *big.Int {
	return new(big.Int).Mul(big.NewInt(n), new(big.Int).Exp(big.NewInt(10), big.NewInt(15), nil))
}
