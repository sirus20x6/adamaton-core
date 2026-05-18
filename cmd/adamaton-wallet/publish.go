package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"regexp"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/stealth"
)

var publishAddressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// runStealthPublish handles `adamaton-wallet stealth publish`.
//
// Submits Registry.setStealthMetaAddress(tokenId, meta) to write the
// caller's stealth meta-address into the soulbound identity token's
// metadata slot (Registry.sol:32, 143). The caller must hold
// METADATA_ROLE on the Registry; on the Sepolia soft-launch this
// means the founder EOA.
//
// Token-id resolution: if --token-id is not given, looks up the
// caller's tokenId via Registry.tokenOf(signer_address). Workers who
// hold their own minted identity find it that way; operators
// publishing on behalf of someone else pass --token-id explicitly.
//
// Flow:
//
//  1. Load meta-address file (output of `stealth gen`).
//  2. Build eth.Client + Signer from --rpc / --chain-id / --key-file.
//  3. Resolve tokenId.
//  4. Submit Registry.setStealthMetaAddress(tokenId, metaBytes) and
//     wait for receipt.
func runStealthPublish(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stealth publish", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		rpc          string
		chainID      int64
		registryAddr string
		keyFile      string
		metaFile     string
		tokenIDStr   string
	)
	fs.StringVar(&rpc, "rpc", "", "RPC URL (required)")
	fs.Int64Var(&chainID, "chain-id", 0, "expected chain ID (required)")
	fs.StringVar(&registryAddr, "registry-address", "", "Registry contract address (required)")
	fs.StringVar(&keyFile, "key-file", "", "path to 0x-prefixed raw hex private key for the METADATA_ROLE holder (required)")
	fs.StringVar(&metaFile, "meta", "", "path to a .meta file (132-hex meta-address output of `stealth gen`) (required)")
	fs.StringVar(&tokenIDStr, "token-id", "", "tokenId to write the meta-address into; default: Registry.tokenOf(signer)")
	fs.Usage = func() {
		fmt.Fprint(stderr, stealthPublishUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if rpc == "" || chainID == 0 || registryAddr == "" || keyFile == "" || metaFile == "" {
		fmt.Fprintln(stderr, "stealth publish: --rpc, --chain-id, --registry-address, --key-file, --meta are all required")
		return exitConfig
	}
	if !publishAddressRegex.MatchString(registryAddr) {
		fmt.Fprintf(stderr, "stealth publish: --registry-address %q must be 0x-prefixed 40-hex\n", registryAddr)
		return exitConfig
	}

	metaHex, err := os.ReadFile(metaFile)
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: read --meta %s: %v\n", metaFile, err)
		return exitConfig
	}
	meta, err := stealth.ParseMetaAddress(strings.TrimSpace(string(metaHex)))
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: parse meta-address: %v\n", err)
		return exitConfig
	}

	keyRaw, err := os.ReadFile(keyFile)
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: read --key-file %s: %v\n", keyFile, err)
		return exitConfig
	}
	keyHex := strings.TrimSpace(string(keyRaw))
	signerKey, err := crypto.HexToECDSA(strings.TrimPrefix(keyHex, "0x"))
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: parse key: %v\n", err)
		return exitConfig
	}
	signerAddr := crypto.PubkeyToAddress(signerKey.PublicKey)

	ctx := context.Background()
	client, err := eth.NewClient(ctx, rpc, big.NewInt(chainID), eth.ContractAddresses{
		Registry: common.HexToAddress(registryAddr),
	})
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: eth client: %v\n", err)
		return exitRuntime
	}
	defer client.Close()
	signer, err := eth.NewSigner(keyHex, big.NewInt(chainID))
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: build signer: %v\n", err)
		return exitRuntime
	}

	registry, err := client.Registry()
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: bind Registry: %v\n", err)
		return exitRuntime
	}

	var tokenID *big.Int
	if tokenIDStr != "" {
		tokenID = new(big.Int)
		if _, ok := tokenID.SetString(strings.TrimPrefix(tokenIDStr, "0x"), 0); !ok {
			fmt.Fprintf(stderr, "stealth publish: --token-id %q must be a decimal or 0x-hex integer\n", tokenIDStr)
			return exitConfig
		}
	} else {
		tokenID, err = registry.TokenOf(&bind.CallOpts{Context: ctx}, signerAddr)
		if err != nil {
			fmt.Fprintf(stderr, "stealth publish: Registry.tokenOf(%s): %v (signer has no minted identity?)\n", signerAddr.Hex(), err)
			return exitRuntime
		}
		if tokenID.Sign() == 0 {
			fmt.Fprintf(stderr, "stealth publish: Registry.tokenOf(%s) returned 0 — signer has no minted identity. Pass --token-id explicitly to publish on someone else's behalf.\n", signerAddr.Hex())
			return exitConfig
		}
	}

	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: transact opts: %v\n", err)
		return exitRuntime
	}
	metaBytes := meta.Bytes()
	tx, err := registry.SetStealthMetaAddress(opts, tokenID, metaBytes)
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: setStealthMetaAddress: %v\n", err)
		return exitRuntime
	}
	fmt.Fprintf(stderr, "stealth publish: tx=%s; waiting for receipt\n", tx.Hash().Hex())
	receipt, err := signer.WaitMined(ctx, client.RPC(), tx)
	if err != nil {
		fmt.Fprintf(stderr, "stealth publish: wait receipt: %v\n", err)
		return exitRuntime
	}
	if receipt.Status != 1 {
		fmt.Fprintf(stderr, "stealth publish: tx reverted (status=%d)\n", receipt.Status)
		return exitRuntime
	}

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{
		"signer":         signerAddr.Hex(),
		"token_id":       tokenID.String(),
		"meta_address":   meta.String(),
		"meta_bytes_hex": "0x" + hex.EncodeToString(metaBytes),
		"registry":       registryAddr,
		"tx_hash":        tx.Hash().Hex(),
		"block_number":   receipt.BlockNumber.Uint64(),
		"gas_used":       receipt.GasUsed,
		"chain_id":       chainID,
	}); err != nil {
		fmt.Fprintf(stderr, "stealth publish: encode summary: %v\n", err)
		return exitRuntime
	}
	return exitOK
}

const stealthPublishUsage = `adamaton-wallet stealth publish — write a stealth meta-address to the Registry

usage: adamaton-wallet stealth publish --rpc <url> --chain-id <int> \
        --registry-address <0x...> --key-file <path> --meta <file> \
        [--token-id <decimal-or-hex>]

flags:
`
