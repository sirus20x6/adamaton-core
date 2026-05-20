#!/usr/bin/env node
// gen-poseidon.js — regenerate the Poseidon EVM bytecode artifacts.
//
// The Phase 8.3 audit accumulator + ZK circuit hash with Poseidon
// over bn254. The on-chain hash is the bytecode emitted by
// circomlibjs.poseidonContract.createCode(n), committed alongside
// this script as poseidon_t{n+1}.bin (Tn+1 = (n+1)-element state =
// n inputs):
//
//   poseidon_t3.bin  — 2 inputs  (Merkle pair, idComm, nullifier)
//   poseidon_t5.bin  — 4 inputs  (leaf: jobId, idComm, pass, severity)
//
// Usage:
//   cd contracts/zk
//   npm install circomlibjs           # one-time
//   node gen-poseidon.js
//
// The output MUST match go-iden3-crypto/poseidon + circomlib's
// poseidon.circom bit-for-bit. The parity test
// (contracts/test/PoseidonParity.t.sol) + the Go test
// (p2p/reputation/zk/poseidon_test.go) both anchor to the iden3
// vector poseidon([1,2]) =
//   7853200120776062878684798364095072458815029376092732009249414926327459813530
// If you regenerate with a circomlibjs version that changes the
// round constants, those tests catch the desync.

const fs = require("fs");
const path = require("path");
const { poseidonContract } = require("circomlibjs");

for (const nInputs of [2, 4]) {
  const code = poseidonContract.createCode(nInputs);
  const outFile = path.join(__dirname, `poseidon_t${nInputs + 1}.bin`);
  fs.writeFileSync(outFile, code);
  console.log(
    `wrote ${outFile} (${(code.length - 2) / 2} bytes of creation code)`,
  );
}
