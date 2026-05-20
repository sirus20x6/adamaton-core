pragma circom 2.1.5;

include "circomlib/circuits/poseidon.circom";
include "circomlib/circuits/comparators.circom";
include "circomlib/circuits/mux1.circom";

/*
 * Adamaton Phase 8.3 — ZK reputation circuit (Poseidon, accumulator,
 * Semaphore nullifier). See contracts/docs/ADR-003-zk-reputation.md
 * (revised 2026-05-19) for the full design.
 *
 * Worker proves: "I hold the identity secret behind >= minPasses
 * passing audit leaves committed in the Audit contract's global
 * accumulator at root `accumulatorRoot`, and the sum of their
 * severityBps is <= maxSeverityBps" — revealing neither the
 * identity nor which leaves.
 *
 * Hash: Poseidon over bn254 (matches contracts/zk/poseidon_t{3,5}.bin
 * + p2p/reputation/zk + the iden3 vectors).
 */

// MerkleInclusion verifies `leaf` is included at `pathIndices`
// (bit per level, 0 = leaf is left child) under `root`, via Poseidon
// pair hashing. Mirrors p2p/reputation/zk.VerifyPoseidonMerkleProof
// and the on-chain IncrementalMerkleTree.
template MerkleInclusion(depth) {
    signal input leaf;
    signal input root;
    signal input pathElements[depth];
    signal input pathIndices[depth];   // each constrained to {0,1}

    signal output isValid;

    component hashers[depth];
    component mux[depth];

    signal cur[depth + 1];
    cur[0] <== leaf;

    for (var i = 0; i < depth; i++) {
        // pathIndices[i] must be a bit.
        pathIndices[i] * (pathIndices[i] - 1) === 0;

        // Select (left, right) ordering based on the path bit:
        //   bit = 0 -> (cur, sibling)
        //   bit = 1 -> (sibling, cur)
        mux[i] = MultiMux1(2);
        mux[i].c[0][0] <== cur[i];
        mux[i].c[0][1] <== pathElements[i];
        mux[i].c[1][0] <== pathElements[i];
        mux[i].c[1][1] <== cur[i];
        mux[i].s <== pathIndices[i];

        hashers[i] = Poseidon(2);
        hashers[i].inputs[0] <== mux[i].out[0];
        hashers[i].inputs[1] <== mux[i].out[1];
        cur[i + 1] <== hashers[i].out;
    }

    // isValid = (computed root == claimed root) as a 0/1 signal.
    component eq = IsEqual();
    eq.in[0] <== cur[depth];
    eq.in[1] <== root;
    isValid <== eq.out;
}

template Reputation(depth, maxN) {
    // ---- Public inputs ----
    signal input accumulatorRoot;
    signal input minAuditedPasses;
    signal input maxSeverityBps;
    signal input contextHash;
    signal input nullifierHash;

    // ---- Private inputs ----
    signal input idSecret;
    signal input idTrapdoor;
    signal input jobId[maxN];
    signal input pass[maxN];            // each {0,1}
    signal input severityBps[maxN];     // 0..10000
    signal input pathElements[maxN][depth];
    signal input pathIndices[maxN][depth];
    signal input includeFlag[maxN];     // each {0,1}

    // ---- Identity commitment + nullifier ----
    component idCommH = Poseidon(2);
    idCommH.inputs[0] <== idSecret;
    idCommH.inputs[1] <== idTrapdoor;
    signal idComm;
    idComm <== idCommH.out;

    component nullH = Poseidon(2);
    nullH.inputs[0] <== idSecret;
    nullH.inputs[1] <== contextHash;
    // Bind the published nullifier to (idSecret, contextHash).
    nullifierHash === nullH.out;

    // ---- Per-leaf processing ----
    component leafH[maxN];
    component incl[maxN];
    component sevRange[maxN];

    signal includedSeverity[maxN];
    signal countAcc[maxN + 1];
    signal sevAcc[maxN + 1];
    countAcc[0] <== 0;
    sevAcc[0] <== 0;

    for (var i = 0; i < maxN; i++) {
        // includeFlag is a bit.
        includeFlag[i] * (includeFlag[i] - 1) === 0;

        // leaf = Poseidon(jobId, idComm, pass, severityBps)
        leafH[i] = Poseidon(4);
        leafH[i].inputs[0] <== jobId[i];
        leafH[i].inputs[1] <== idComm;
        leafH[i].inputs[2] <== pass[i];
        leafH[i].inputs[3] <== severityBps[i];

        // Merkle inclusion against the accumulator root.
        incl[i] = MerkleInclusion(depth);
        incl[i].leaf <== leafH[i].out;
        incl[i].root <== accumulatorRoot;
        for (var d = 0; d < depth; d++) {
            incl[i].pathElements[d] <== pathElements[i][d];
            incl[i].pathIndices[d] <== pathIndices[i][d];
        }

        // For INCLUDED leaves, enforce: inclusion valid AND pass==1.
        // includeFlag * (1 - isValid) == 0   -> included => valid
        includeFlag[i] * (1 - incl[i].isValid) === 0;
        // includeFlag * (1 - pass) == 0       -> included => pass
        includeFlag[i] * (1 - pass[i]) === 0;
        // pass is a bit.
        pass[i] * (pass[i] - 1) === 0;

        // Severity range: 0 <= severityBps <= 10000.
        sevRange[i] = LessEqThan(14); // 10000 < 2^14
        sevRange[i].in[0] <== severityBps[i];
        sevRange[i].in[1] <== 10000;
        sevRange[i].out === 1;

        // Accumulate count + severity, gated by includeFlag.
        countAcc[i + 1] <== countAcc[i] + includeFlag[i];
        includedSeverity[i] <== includeFlag[i] * severityBps[i];
        sevAcc[i + 1] <== sevAcc[i] + includedSeverity[i];
    }

    // ---- Predicates ----
    // count >= minAuditedPasses. maxN <= 16 < 2^8; minPasses <= 255.
    component countOk = GreaterEqThan(8);
    countOk.in[0] <== countAcc[maxN];
    countOk.in[1] <== minAuditedPasses;
    countOk.out === 1;

    // sumSeverity <= maxSeverityBps. Max sum = 16*10000 = 160000 < 2^18.
    component sevOk = LessEqThan(18);
    sevOk.in[0] <== sevAcc[maxN];
    sevOk.in[1] <== maxSeverityBps;
    sevOk.out === 1;

    // contextHash is bound via the nullifier above; it's a public
    // input so the verifier contract re-derives + matches it.
}

component main {public [
    accumulatorRoot,
    minAuditedPasses,
    maxSeverityBps,
    contextHash,
    nullifierHash
]} = Reputation(20, 16);
