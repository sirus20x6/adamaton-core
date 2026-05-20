// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

import {IReputationVerifier} from "./interfaces/IReputationVerifier.sol";
import {Groth16Verifier} from "./Groth16Verifier.sol";

/// @title ReputationVerifier
/// @notice Phase 8.3 — production IReputationVerifier wrapping the
///         snarkjs-generated Groth16Verifier for the reputation
///         circuit (contracts/zk/reputation.circom, depth 20, maxN 16).
/// @dev    The generated verifier (src/Groth16Verifier.sol) is kept
///         BYTE-FOR-BYTE as snarkjs emitted it. This wrapper only
///         adapts the calling convention: it decodes the ABI-encoded
///         proof blob into the (A, B, C) points, packs the six public
///         inputs into the circuit's 5-signal layout, and forwards to
///         `verifyProof`. Public-signal ordering MUST match the
///         circom `main` declaration:
///           [accumulatorRoot, minAuditedPasses, maxSeverityBps,
///            contextHash, nullifierHash].
///
///         Trusted setup: Powers-of-Tau (bn254, 2^19) + circuit-
///         specific Groth16 ceremony (contribute + public beacon).
///         The verification key is committed at
///         contracts/zk/verification_key.json; verificationKeyHash()
///         below is its on-chain fingerprint.
contract ReputationVerifier is IReputationVerifier {
    Groth16Verifier public immutable groth16;

    /// @dev Proof blob malformed (wrong length / undecodable).
    error ProofMalformed();

    constructor() {
        groth16 = new Groth16Verifier();
    }

    /// @inheritdoc IReputationVerifier
    /// @dev `proof` is `abi.encode(uint256[2] a, uint256[2][2] b,
    ///      uint256[2] c)` — the three Groth16 points as snarkjs's
    ///      `solidityCalldata` emits them (B already in the
    ///      coordinate order verifyProof expects). Returns the
    ///      verifier's bool; an invalid proof yields false rather
    ///      than reverting.
    function verify(
        bytes calldata proof,
        bytes32 accumulatorRoot,
        uint8 minAuditedPasses,
        uint16 maxSeverityBps,
        bytes32 contextHash,
        bytes32 nullifierHash
    ) external view returns (bool ok) {
        if (proof.length != 32 * 8) revert ProofMalformed();
        return _verify(
            proof,
            _pubSignals(accumulatorRoot, minAuditedPasses, maxSeverityBps, contextHash, nullifierHash)
        );
    }

    /// @dev Run the pairing check via a low-level staticcall. The
    ///      proof blob is `abi.encode(uint256[2] A, uint256[2][2] B,
    ///      uint256[2] C)` — all static types, so it is byte-identical
    ///      to verifyProof's first three (A‖B‖C, 256 bytes) calldata
    ///      arguments. Appending the encoded 5-signal array yields the
    ///      exact calldata verifyProof expects. Forwarding raw bytes
    ///      sidesteps the legacy ABI encoder's stack-too-deep on the
    ///      nested memory array (the project keeps via_ir=false for
    ///      UUPS storage-layout reasoning).
    function _verify(bytes calldata proof, uint256[5] memory pubSignals)
        internal
        view
        returns (bool)
    {
        (bool success, bytes memory ret) = address(groth16).staticcall(
            abi.encodePacked(Groth16Verifier.verifyProof.selector, proof, abi.encode(pubSignals))
        );
        return success && ret.length == 32 && abi.decode(ret, (bool));
    }

    /// @dev Pack the six public inputs into the circuit's 5-signal
    ///      layout. Factored out so `verify` stays under the
    ///      stack-depth limit without via-IR (the project keeps
    ///      via_ir=false for UUPS storage-layout reasoning).
    function _pubSignals(
        bytes32 accumulatorRoot,
        uint8 minAuditedPasses,
        uint16 maxSeverityBps,
        bytes32 contextHash,
        bytes32 nullifierHash
    ) internal pure returns (uint256[5] memory pubSignals) {
        pubSignals[0] = uint256(accumulatorRoot);
        pubSignals[1] = uint256(minAuditedPasses);
        pubSignals[2] = uint256(maxSeverityBps);
        pubSignals[3] = uint256(contextHash);
        pubSignals[4] = uint256(nullifierHash);
    }

    /// @inheritdoc IReputationVerifier
    /// @dev keccak256 over the abi-encoded verification-key fields
    ///      (alpha1, beta2, gamma2, delta2, IC[0..5]) as they appear
    ///      in the generated verifier. Changes iff the VK changes, so
    ///      off-chain consumers can pin one fingerprint and detect a
    ///      verifier-contract swap with a single state read.
    function verificationKeyHash() external pure returns (bytes32) {
        uint256[26] memory vk;
        // alpha1 (G1)
        vk[0] = 13384177521613508063547050233389999429981789995083678474749029807891485023184;
        vk[1] = 3140780900393319636538279152535018630348289579041961456508506379755756938780;
        // beta2 (G2)
        vk[2] = 11290625154995081604664329931459092172034686551566355530531227713819912478389;
        vk[3] = 19391197713849996653728089386237895320843448582656541471575946886251704009655;
        vk[4] = 4970641418846567281501119456936940505086095548309439937163013126268670511005;
        vk[5] = 11692119668918253473004611081090554723105508868437372476793158646471100125109;
        // gamma2 (G2)
        vk[6] = 11559732032986387107991004021392285783925812861821192530917403151452391805634;
        vk[7] = 10857046999023057135944570762232829481370756359578518086990519993285655852781;
        vk[8] = 4082367875863433681332203403145435568316851327593401208105741076214120093531;
        vk[9] = 8495653923123431417604973247489272438418190587263600148770280649306958101930;
        // delta2 (G2)
        vk[10] = 6053430980211489058608621569398161375640428896784058895989835317968705129351;
        vk[11] = 18804638115802232251464354767851029684200691390192130322982859348387592808895;
        vk[12] = 3541696180263444969656472572025894258917495355149193275733358232053627924673;
        vk[13] = 9321325464408648947987601284059648577228509572479771593620101166410936936966;
        // IC[0..5] (G1)
        vk[14] = 15818546347844549427411021272660775448519803855000825908605575462743944135805;
        vk[15] = 21159365114251793799376936121541264978158325408704668877131113261413028155514;
        vk[16] = 1702657022392147072696020744971855972065926012935920724699992423482376373617;
        vk[17] = 7920746164350536582786072511635554038658118901382736129472596340774125169977;
        vk[18] = 2983048772247460305320771952577446369747885167054579767030657899295606680089;
        vk[19] = 11790914158770828949129566174603198460299048764988083568984080648109366592083;
        vk[20] = 1696260034182704556706129885689997048423660622415290347129112052063616383144;
        vk[21] = 10943899205478018184619568278054554630355919839396572549730304411856594387656;
        vk[22] = 10576396410232533788862616073175815054609835460435546791376907232127259853318;
        vk[23] = 11797524294632867605210363559898278163325105796277252765331463871515644094488;
        vk[24] = 18026964314311732389484772741705085422330779077240494617565532701746152389217;
        vk[25] = 16025961397443326132488789265866705152664446694155862262351094410929577686;
        return keccak256(abi.encode(vk));
    }
}
