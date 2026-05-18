package main

import (
	"context"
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
)

var pubRootAddressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// runReputationPublishRoot writes a freshly-rebuilt commitment root
// to Registry.setCommitmentRoot on-chain. Caller must hold
// METADATA_ROLE on the Registry; on the Sepolia soft-launch this
// means the founder EOA.
//
// --token-id defaults to Registry.tokenOf(signer) — the worker's
// own minted identity. Operators publishing on behalf of someone
// else pass --token-id explicitly.
func runReputationPublishRoot(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("reputation publish-root", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		rpc          string
		chainID      int64
		registryAddr string
		keyFile      string
		rootHex      string
		tokenIDStr   string
	)
	fs.StringVar(&rpc, "rpc", "", "RPC URL (required)")
	fs.Int64Var(&chainID, "chain-id", 0, "expected chain ID (required)")
	fs.StringVar(&registryAddr, "registry-address", "", "Registry contract address (required)")
	fs.StringVar(&keyFile, "key-file", "", "path to 0x-prefixed raw hex private key for the METADATA_ROLE holder (required)")
	fs.StringVar(&rootHex, "root", "", "new commitment root, 0x-prefixed 32-byte hex (required; output of `reputation rebuild`)")
	fs.StringVar(&tokenIDStr, "token-id", "", "tokenId to write into; default: Registry.tokenOf(signer)")
	fs.Usage = func() {
		fmt.Fprint(stderr, reputationPublishRootUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if rpc == "" || chainID == 0 || registryAddr == "" || keyFile == "" || rootHex == "" {
		fmt.Fprintln(stderr, "reputation publish-root: --rpc, --chain-id, --registry-address, --key-file, --root are all required")
		return exitConfig
	}
	if !pubRootAddressRegex.MatchString(registryAddr) {
		fmt.Fprintf(stderr, "reputation publish-root: --registry-address %q must be 0x-prefixed 40-hex\n", registryAddr)
		return exitConfig
	}
	root := common.HexToHash(rootHex)
	// HexToHash silently zero-pads malformed input; refuse anything
	// that doesn't match the canonical 32-byte form so a typo can't
	// silently publish the empty root.
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(rootHex)), "0x") || len(strings.TrimSpace(rootHex)) != 66 {
		fmt.Fprintf(stderr, "reputation publish-root: --root %q must be 0x + 64 hex chars\n", rootHex)
		return exitConfig
	}

	keyRaw, err := os.ReadFile(keyFile)
	if err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: read --key-file %s: %v\n", keyFile, err)
		return exitConfig
	}
	keyHex := strings.TrimSpace(string(keyRaw))
	signerKey, err := crypto.HexToECDSA(strings.TrimPrefix(keyHex, "0x"))
	if err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: parse key: %v\n", err)
		return exitConfig
	}
	signerAddr := crypto.PubkeyToAddress(signerKey.PublicKey)

	ctx := context.Background()
	client, err := eth.NewClient(ctx, rpc, big.NewInt(chainID), eth.ContractAddresses{
		Registry: common.HexToAddress(registryAddr),
	})
	if err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: eth client: %v\n", err)
		return exitRuntime
	}
	defer client.Close()
	signer, err := eth.NewSigner(keyHex, big.NewInt(chainID))
	if err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: build signer: %v\n", err)
		return exitRuntime
	}

	registry, err := client.Registry()
	if err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: bind Registry: %v\n", err)
		return exitRuntime
	}

	var tokenID *big.Int
	if tokenIDStr != "" {
		tokenID = new(big.Int)
		if _, ok := tokenID.SetString(strings.TrimPrefix(tokenIDStr, "0x"), 0); !ok {
			fmt.Fprintf(stderr, "reputation publish-root: --token-id %q must be decimal or 0x-hex\n", tokenIDStr)
			return exitConfig
		}
	} else {
		tokenID, err = registry.TokenOf(&bind.CallOpts{Context: ctx}, signerAddr)
		if err != nil {
			fmt.Fprintf(stderr, "reputation publish-root: Registry.tokenOf(%s): %v\n", signerAddr.Hex(), err)
			return exitRuntime
		}
		if tokenID.Sign() == 0 {
			fmt.Fprintf(stderr, "reputation publish-root: Registry.tokenOf(%s) returned 0 — signer has no minted identity. Pass --token-id explicitly.\n", signerAddr.Hex())
			return exitConfig
		}
	}

	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: transact opts: %v\n", err)
		return exitRuntime
	}
	tx, err := registry.SetCommitmentRoot(opts, tokenID, root)
	if err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: setCommitmentRoot: %v\n", err)
		return exitRuntime
	}
	fmt.Fprintf(stderr, "reputation publish-root: tx=%s; waiting for receipt\n", tx.Hash().Hex())
	receipt, err := signer.WaitMined(ctx, client.RPC(), tx)
	if err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: wait receipt: %v\n", err)
		return exitRuntime
	}
	if receipt.Status != 1 {
		fmt.Fprintf(stderr, "reputation publish-root: tx reverted (status=%d)\n", receipt.Status)
		return exitRuntime
	}

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{
		"signer":          signerAddr.Hex(),
		"token_id":        tokenID.String(),
		"commitment_root": root.Hex(),
		"registry":        registryAddr,
		"tx_hash":         tx.Hash().Hex(),
		"block_number":    receipt.BlockNumber.Uint64(),
		"gas_used":        receipt.GasUsed,
		"chain_id":        chainID,
	}); err != nil {
		fmt.Fprintf(stderr, "reputation publish-root: encode summary: %v\n", err)
		return exitRuntime
	}
	return exitOK
}

const reputationPublishRootUsage = `adamaton-wallet reputation publish-root — write a commitment root to Registry

usage: adamaton-wallet reputation publish-root \
        --rpc <url> --chain-id <int> --registry-address <0x...> \
        --key-file <path> --root <0x...> [--token-id <decimal-or-hex>]

flags:
`
