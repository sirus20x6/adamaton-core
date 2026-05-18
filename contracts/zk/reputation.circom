pragma circom 2.1.5;

/*
 * Adamaton Phase 8.3 — ZK reputation circuit.
 *
 * Worker proves: "I have ≥ minPasses leaves committed under
 * commitmentRoot, each a passing audit, and the sum of severityBps
 * across the included leaves is ≤ maxSeverityBps".
 *
 * The circuit reveals NOTHING about which leaves were used — the
 * Merkle paths + leaf preimages are private. Only the predicate
 * outputs are public.
 *
 * Public inputs:
 *   commitmentRoot   bn254 field element holding the worker's
 *                    Registry.commitmentRootOf(tokenId) at proving
 *                    time.
 *   minPasses        the predicate's count threshold.
 *   maxSeverityBps   the predicate's aggregate severity ceiling.
 *   contextHash      domain-separation digest tying the proof to a
 *                    specific consumer (orchestrator computes from
 *                    jobId + expiration + verifier address). The
 *                    verifier contract recomputes + asserts match.
 *
 * Private inputs (per leaf i in 0..maxN-1):
 *   jobId_i          bytes32 packed as 2 × 128-bit field elements
 *                    (bn254 modulus is ~254 bits; bytes32 doesn't
 *                    fit in one field element so we split).
 *   pass_i           1 / 0.
 *   severityBps_i    int16 → bn254 (we constrain |sev| ≤ 10000).
 *   sigsCommit_i     bytes32 (the keccak of the signature bag, NOT
 *                    the signatures themselves; the on-chain Audit
 *                    contract did the verifier-quorum check before
 *                    emitting the leafHash).
 *   pathElem_i[20]   Merkle sibling hashes.
 *   pathBits_i[20]   left/right indicators (0/1).
 *   includeFlag_i    1 if this slot contributes to the predicate,
 *                    0 if it's padding.
 *
 * Constraints:
 *   1. For each included slot:
 *        leaf_i = keccak256(abi.encode(jobId_i, pass_i,
 *                                      severityBps_i, sigsCommit_i))
 *        MerkleVerify(leaf_i, path_i, bits_i, commitmentRoot) == 1
 *   2. For each included slot: pass_i == 1.
 *   3. Severities in range: -10000 ≤ severityBps_i ≤ 10000.
 *   4. count(includeFlag_i == 1) ≥ minPasses.
 *   5. sum_i(includeFlag_i × max(0, severityBps_i)) ≤ maxSeverityBps.
 *      (Negative severities are clamped to 0 since the worker
 *      shouldn't be penalised for over-performing on similarity.
 *      maxSeverityBps is a cap on BAD work allowed in the proof.)
 *   6. No double-counting: jobId_i pairwise distinct across
 *      included slots. Encoded by sorting + adjacent-pair check.
 *   7. contextHash equals the publicInputsHash committed by the
 *      verifier contract (caller-side check; the circuit only
 *      passes contextHash through as a public output so the
 *      verifier can replay it).
 *
 * Hash choice: keccak256 (matches Audit.sol's emission and
 * p2p/reputation/zk.ComputeLeafHash). circomlib's `Keccak`
 * gadget is expensive (~150k constraints per hash); for v1.2 we
 * accept the cost. v1.3 will swap to Poseidon over bn254 for
 * a ~100x constraint reduction, simultaneously flipping the
 * on-chain Audit emission. Not in 8.3 scope.
 *
 * Field-layout convention: bytes32 values are split into two
 * 128-bit halves (high, low). Inside the circuit they live as
 * two bn254 field elements; the verifier contract recombines them
 * via uint256(hi) << 128 | low before exposing as a single
 * bytes32.
 *
 * NOTE: this file is the canonical specification of the circuit.
 * It is NOT yet compiled — circom 2.1.5 + snarkjs + a Powers of
 * Tau ceremony output are needed. See contracts/zk/README.md
 * for the build pipeline. Until that runs, MockReputationVerifier.sol
 * stands in.
 */

// Imports from circomlib. The setup must point circom at a circomlib
// checkout; see contracts/zk/README.md for the exact incantation.
// include "circomlib/circuits/keccak.circom";
// include "circomlib/circuits/comparators.circom";
// include "circomlib/circuits/mux1.circom";

template Bytes32Split() {
    // Splits a bytes32 (passed as two 128-bit field elements:
    // hi-128 and lo-128) into a single 256-bit value usable inside
    // the keccak gadget. The placeholder skeleton here just
    // multiplexes; the real version uses circomlib's Bits2Num /
    // Num2Bits.
    signal input hi;      // upper 128 bits
    signal input lo;      // lower 128 bits
    signal output value;  // hi * 2^128 + lo

    value <== hi * (1 << 128) + lo;
}

template LeafHash() {
    // Compute leafHash = keccak256(abi.encode(jobId, pass, sev,
    //                                         sigsCommit)).
    // abi.encode lays each value out in a 32-byte slot:
    //   slot 0: jobId
    //   slot 1: pass (1/0 in the rightmost byte, rest zero)
    //   slot 2: severityBps as int256 (sign-extended)
    //   slot 3: sigsCommit
    //
    // The real circuit uses circomlib's Keccak template (32-byte
    // output, 128-byte input). This skeleton declares the
    // interface so callers wire correctly.

    signal input jobIdHi;
    signal input jobIdLo;
    signal input pass;
    signal input severityBps;
    signal input sigsCommitHi;
    signal input sigsCommitLo;

    signal output leafHi;
    signal output leafLo;

    // TODO(circom-compile): wire to circomlib Keccak with the 4
    // × 32-byte abi.encode layout. Until then this template is
    // a placeholder that doesn't constrain anything — DO NOT
    // ship compiled artifacts from this file unmodified.
}

template MerkleVerifyKeccak(depth) {
    // Verifies that `leaf` is included in the tree at `root` via
    // the given path. Mirrors p2p/reputation/zk.VerifyMerkleProof.
    signal input leafHi;
    signal input leafLo;
    signal input rootHi;
    signal input rootLo;
    signal input pathElemHi[depth];
    signal input pathElemLo[depth];
    signal input pathBits[depth];  // 0 = leaf is left child, 1 = right

    signal output isValid;

    // TODO(circom-compile): per-level hashPair conditional on
    // pathBits, terminating at root.
    isValid <== 1;
}

template Reputation(depth, maxN) {
    // Public inputs.
    signal input commitmentRootHi;
    signal input commitmentRootLo;
    signal input minPasses;
    signal input maxSeverityBps;
    signal input contextHash;

    // Private inputs.
    signal input jobIdHi[maxN];
    signal input jobIdLo[maxN];
    signal input pass[maxN];
    signal input severityBps[maxN];
    signal input sigsCommitHi[maxN];
    signal input sigsCommitLo[maxN];
    signal input pathElemHi[maxN][depth];
    signal input pathElemLo[maxN][depth];
    signal input pathBits[maxN][depth];
    signal input includeFlag[maxN];

    // Pass-through public output: the orchestrator's contextHash
    // is bound to the proof so a replayed proof for a different
    // job fails the caller's recomputation check.
    signal output contextHashOut;
    contextHashOut <== contextHash;

    // Per-slot computation.
    component leafH[maxN];
    component merkle[maxN];
    signal includedCount;
    signal severitySum;

    // Initialise accumulators to zero; constraint accumulators
    // grow via fan-in addition.
    includedCount <== 0;
    severitySum <== 0;

    for (var i = 0; i < maxN; i++) {
        leafH[i] = LeafHash();
        leafH[i].jobIdHi <== jobIdHi[i];
        leafH[i].jobIdLo <== jobIdLo[i];
        leafH[i].pass <== pass[i];
        leafH[i].severityBps <== severityBps[i];
        leafH[i].sigsCommitHi <== sigsCommitHi[i];
        leafH[i].sigsCommitLo <== sigsCommitLo[i];

        merkle[i] = MerkleVerifyKeccak(depth);
        merkle[i].leafHi <== leafH[i].leafHi;
        merkle[i].leafLo <== leafH[i].leafLo;
        merkle[i].rootHi <== commitmentRootHi;
        merkle[i].rootLo <== commitmentRootLo;
        for (var d = 0; d < depth; d++) {
            merkle[i].pathElemHi[d] <== pathElemHi[i][d];
            merkle[i].pathElemLo[d] <== pathElemLo[i][d];
            merkle[i].pathBits[d] <== pathBits[i][d];
        }

        // includeFlag is 0/1; if 1, require Merkle path valid AND
        // pass == 1. If 0, skip (this slot is padding).
        //
        // The constraints below are placeholder shape; the real
        // circuit uses an IsEqual + Mux1 pattern from circomlib
        // so each included slot binds path validity + pass + a
        // sum contribution.
        //
        // TODO(circom-compile): wire the includeFlag conditional.

        // Severity-sum contribution: max(0, severityBps[i]) when
        // included, 0 when padding. The "max(0, ...)" clamps so
        // workers can't subtract bad audits from good ones.
        // TODO(circom-compile): circomlib LessEqThan + Mux1.
    }

    // Predicate enforcement.
    // TODO(circom-compile): GreaterEqThan(includedCount, minPasses)
    // and LessEqThan(severitySum, maxSeverityBps), both with
    // assertion (constraint == 1).
}

component main {public [commitmentRootHi, commitmentRootLo, minPasses, maxSeverityBps, contextHash]} = Reputation(20, 16);
