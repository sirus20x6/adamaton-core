# `contracts/zk` — Phase 8.3 reputation circuit pipeline

The circom source for the Adamaton ZK reputation circuit. See
[ADR-003](../docs/ADR-003-zk-reputation.md) for the design.

## Status

- `reputation.circom` — **compilable** circuit (Poseidon +
  accumulator inclusion + Semaphore nullifier + count/severity
  predicates, per the 2026-05-19 ADR revision). Verified to
  compile with circom 2.2.3 + circomlib at depth=20, maxN=16:

  ```
  non-linear constraints: 84386
  linear constraints:     95324
  public inputs:          5     (accumulatorRoot, minAuditedPasses,
                                 maxSeverityBps, contextHash, nullifierHash)
  private inputs:         706
  wires:                  180001
  ```

  84k non-linear constraints fits pot17 (131k) and pot18 (262k)
  with headroom — the validation that the keccak→Poseidon switch
  (PR 4b-1) was necessary: a keccak version would have been ~50M
  constraints, ~200x over any reasonable ceiling.

  The trusted-setup ceremony + generated `ReputationVerifier.sol`
  (wrapped to `IReputationVerifier`) + fixture-proof Foundry tests
  are PR 4b-3b. `zk/build/` (the r1cs/wasm/sym compile outputs) is
  gitignored — regenerate with the build pipeline below.
- `poseidon_t3.bin` / `poseidon_t5.bin` — circomlibjs-generated
  Poseidon EVM bytecode (2-input + 4-input over bn254). Deployed
  via CREATE; the consuming contract holds the address. Output
  matches `go-iden3-crypto/poseidon` + the circom circuit
  bit-for-bit, pinned by `test/PoseidonParity.t.sol` +
  `p2p/reputation/zk/poseidon_test.go` against the iden3 vector
  `poseidon([1,2]) = 7853200…459813530`. Regenerate with
  `gen-poseidon.js` (see below).
- `gen-poseidon.js` — regenerates the `.bin` artifacts. Run after
  bumping circomlibjs (the round constants must stay in sync with
  Go + circom — the parity tests catch a desync).
- `MockReputationVerifier.sol` (in `../src/`) stands in for the
  real Groth16 verifier until PR 4b-3 lands.

### Poseidon bytecode regeneration

```sh
cd contracts/zk
npm install circomlibjs    # one-time
node gen-poseidon.js       # rewrites poseidon_t3.bin + poseidon_t5.bin
cd .. && forge test --match-contract PoseidonParityTest   # confirm parity
```

## Build pipeline (operator instructions for PR 4b+)

Toolchain prerequisites:

```sh
# circom 2.1.5
git clone https://github.com/iden3/circom && cd circom
cargo build --release
sudo cp target/release/circom /usr/local/bin

# snarkjs (Node)
npm install -g snarkjs

# circomlib (gadgets)
git clone https://github.com/iden3/circomlib /opt/circomlib
```

Compile the circuit (run from `contracts/`):

```sh
circom zk/reputation.circom --r1cs --wasm --sym -o zk/build \
  -l /opt/circomlib/circuits
```

Trusted setup (Groth16):

```sh
# 1. Powers of Tau — download the largest power-of-2 ≥ #constraints
#    from the existing Hermez ceremony (no per-circuit ceremony
#    needed for Phase 1):
wget https://hermez.s3-eu-west-1.amazonaws.com/powersOfTau28_hez_final_18.ptau \
  -O zk/build/pot18.ptau

# 2. Phase 2 (per-circuit). REQUIRES at least one independent
#    contributor; ideally ≥3. Each contributor introduces
#    randomness that's destroyed afterward.
snarkjs groth16 setup \
  zk/build/reputation.r1cs \
  zk/build/pot18.ptau \
  zk/build/reputation_0000.zkey

snarkjs zkey contribute \
  zk/build/reputation_0000.zkey \
  zk/build/reputation_0001.zkey \
  --name="contributor 1" -v

# (Repeat zkey contribute for additional contributors.)

snarkjs zkey beacon \
  zk/build/reputation_final.zkey \
  zk/build/reputation_final.zkey \
  0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20 \
  10 \
  -n "final beacon"

# 3. Export verification key + Solidity verifier.
snarkjs zkey export verificationkey \
  zk/build/reputation_final.zkey zk/build/verification_key.json

snarkjs zkey export solidityverifier \
  zk/build/reputation_final.zkey src/ReputationVerifier.sol
```

The generated `src/ReputationVerifier.sol` is wrapped (rename +
implement `IReputationVerifier.sol`) in PR 4b. The verification
key's hash is exposed via `verificationKeyHash()` so consumers
can detect verifier swaps.

## Threat model considerations

- **Ceremony integrity**: ≥3 independent contributors required.
  If any one contributor honestly destroys their toxic waste,
  the resulting setup is sound.
- **Beacon**: the final `zkey beacon` step folds in public
  randomness (typically a recent Bitcoin / Ethereum block hash)
  to bound the worst-case adversary controlling all earlier
  contributors.
- **Circuit changes**: any change to `reputation.circom` (even
  cosmetic) invalidates the setup. New circuits = new ceremony
  + new verifier contract address + simultaneous swap on the
  orchestrator's verifier pin.
