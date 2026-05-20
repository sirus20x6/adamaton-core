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
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
)

// runReputationRegisterIdComm registers the caller's Semaphore identity
// commitment on their own Registry identity token via
// Registry.registerIdComm (Phase 8.3 PR 7). This is self-service: the
// transaction signer must be the token owner, since only the worker
// knows the (idSecret, idTrapdoor) preimage behind idComm. The audit
// accumulator then attributes the worker's outcome leaves to this
// commitment instead of their EOA.
func runReputationRegisterIdComm(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("reputation register-idcomm", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		rpc          string
		chainID      int64
		registryAddr string
		keyFile      string
		idCommHex    string
	)
	fs.StringVar(&rpc, "rpc", "", "RPC URL (required)")
	fs.Int64Var(&chainID, "chain-id", 0, "expected chain ID (required)")
	fs.StringVar(&registryAddr, "registry-address", "", "Registry contract address (required)")
	fs.StringVar(&keyFile, "key-file", "", "path to 0x-prefixed raw hex private key for the token owner (required)")
	fs.StringVar(&idCommHex, "idcomm", "", "Semaphore identity commitment Poseidon(idSecret,idTrapdoor), 0x-prefixed 32-byte hex (required)")
	fs.Usage = func() {
		fmt.Fprint(stderr, reputationRegisterIdCommUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if rpc == "" || chainID == 0 || registryAddr == "" || keyFile == "" || idCommHex == "" {
		fmt.Fprintln(stderr, "reputation register-idcomm: --rpc, --chain-id, --registry-address, --key-file, --idcomm are all required")
		return exitConfig
	}
	if !pubRootAddressRegex.MatchString(registryAddr) {
		fmt.Fprintf(stderr, "reputation register-idcomm: --registry-address %q must be 0x-prefixed 40-hex\n", registryAddr)
		return exitConfig
	}
	// Reject anything that isn't the canonical 0x + 64-hex form so a
	// typo can't silently register the zero commitment (which the
	// contract rejects anyway, but fail early + clearly).
	trimmed := strings.TrimSpace(idCommHex)
	if !strings.HasPrefix(strings.ToLower(trimmed), "0x") || len(trimmed) != 66 {
		fmt.Fprintf(stderr, "reputation register-idcomm: --idcomm %q must be 0x + 64 hex chars\n", idCommHex)
		return exitConfig
	}
	idComm := common.HexToHash(trimmed)
	if idComm == (common.Hash{}) {
		fmt.Fprintln(stderr, "reputation register-idcomm: --idcomm must be non-zero")
		return exitConfig
	}

	keyRaw, err := os.ReadFile(keyFile)
	if err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: read --key-file %s: %v\n", keyFile, err)
		return exitConfig
	}
	keyHex := strings.TrimSpace(string(keyRaw))
	signerKey, err := crypto.HexToECDSA(strings.TrimPrefix(keyHex, "0x"))
	if err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: parse key: %v\n", err)
		return exitConfig
	}
	signerAddr := crypto.PubkeyToAddress(signerKey.PublicKey)

	ctx := context.Background()
	client, err := eth.NewClient(ctx, rpc, big.NewInt(chainID), eth.ContractAddresses{
		Registry: common.HexToAddress(registryAddr),
	})
	if err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: eth client: %v\n", err)
		return exitRuntime
	}
	defer client.Close()
	signer, err := eth.NewSigner(keyHex, big.NewInt(chainID))
	if err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: build signer: %v\n", err)
		return exitRuntime
	}

	registry, err := client.Registry()
	if err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: bind Registry: %v\n", err)
		return exitRuntime
	}

	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: transact opts: %v\n", err)
		return exitRuntime
	}
	tx, err := registry.RegisterIdComm(opts, idComm)
	if err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: registerIdComm: %v\n", err)
		return exitRuntime
	}
	fmt.Fprintf(stderr, "reputation register-idcomm: tx=%s; waiting for receipt\n", tx.Hash().Hex())
	receipt, err := signer.WaitMined(ctx, client.RPC(), tx)
	if err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: wait receipt: %v\n", err)
		return exitRuntime
	}
	if receipt.Status != 1 {
		fmt.Fprintf(stderr, "reputation register-idcomm: tx reverted (status=%d) — does the signer own a minted identity?\n", receipt.Status)
		return exitRuntime
	}

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{
		"signer":       signerAddr.Hex(),
		"id_comm":      idComm.Hex(),
		"registry":     registryAddr,
		"tx_hash":      tx.Hash().Hex(),
		"block_number": receipt.BlockNumber.Uint64(),
		"gas_used":     receipt.GasUsed,
		"chain_id":     chainID,
	}); err != nil {
		fmt.Fprintf(stderr, "reputation register-idcomm: encode summary: %v\n", err)
		return exitRuntime
	}
	return exitOK
}

const reputationRegisterIdCommUsage = `adamaton-wallet reputation register-idcomm — register your Semaphore identity commitment

usage: adamaton-wallet reputation register-idcomm \
        --rpc <url> --chain-id <int> --registry-address <0x...> \
        --key-file <path> --idcomm <0x...>

Self-service: the --key-file signer must own a minted Registry identity
token. idComm = Poseidon(idSecret, idTrapdoor); only you can set it.

flags:
`
