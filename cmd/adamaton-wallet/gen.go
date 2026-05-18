package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/stealth"
)

// runStealthGen handles `adamaton-wallet stealth gen`.
//
// Generates fresh (spending, viewing) SECP256k1 keypairs and the
// derived 66-byte meta-address. Writes three files under <keystore>/<name>:
//
//	<name>.spending.key  — 32-byte hex of the spending secret (cold)
//	<name>.viewing.key   — 32-byte hex of the viewing secret (scanner)
//	<name>.meta          — 132-hex of the meta-address bytes
//
// All three are written with 600 perms. The directory is mkdir-p'd
// with 700 perms.
//
// stdout receives a JSON summary so shell consumers can pipe it.
func runStealthGen(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stealth gen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		keystoreDir string
		name        string
		force       bool
	)
	fs.StringVar(&keystoreDir, "keystore", defaultKeystoreDir(), "directory to write key files into (created with 700 perms)")
	fs.StringVar(&name, "name", "default", "logical name for the keypair; becomes the filename prefix")
	fs.BoolVar(&force, "force", false, "overwrite existing files at <keystore>/<name>.*")
	fs.Usage = func() {
		fmt.Fprint(stderr, stealthGenUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	if name == "" {
		fmt.Fprintln(stderr, "stealth gen: --name must be non-empty")
		return exitConfig
	}

	spendingPath := filepath.Join(keystoreDir, name+".spending.key")
	viewingPath := filepath.Join(keystoreDir, name+".viewing.key")
	metaPath := filepath.Join(keystoreDir, name+".meta")

	if !force {
		for _, p := range []string{spendingPath, viewingPath, metaPath} {
			if _, err := os.Stat(p); err == nil {
				fmt.Fprintf(stderr, "stealth gen: refusing to overwrite existing %s (pass --force)\n", p)
				return exitConfig
			}
		}
	}

	if err := os.MkdirAll(keystoreDir, 0o700); err != nil {
		fmt.Fprintf(stderr, "stealth gen: mkdir %s: %v\n", keystoreDir, err)
		return exitRuntime
	}

	spending, err := crypto.GenerateKey()
	if err != nil {
		fmt.Fprintf(stderr, "stealth gen: generate spending key: %v\n", err)
		return exitRuntime
	}
	viewing, err := crypto.GenerateKey()
	if err != nil {
		fmt.Fprintf(stderr, "stealth gen: generate viewing key: %v\n", err)
		return exitRuntime
	}
	meta, err := stealth.PackMetaAddress(&spending.PublicKey, &viewing.PublicKey)
	if err != nil {
		fmt.Fprintf(stderr, "stealth gen: pack meta-address: %v\n", err)
		return exitRuntime
	}

	if err := writeSecret(spendingPath, hex.EncodeToString(crypto.FromECDSA(spending))); err != nil {
		fmt.Fprintf(stderr, "stealth gen: write spending key: %v\n", err)
		return exitRuntime
	}
	if err := writeSecret(viewingPath, hex.EncodeToString(crypto.FromECDSA(viewing))); err != nil {
		fmt.Fprintf(stderr, "stealth gen: write viewing key: %v\n", err)
		return exitRuntime
	}
	if err := writeSecret(metaPath, hex.EncodeToString(meta[:])); err != nil {
		fmt.Fprintf(stderr, "stealth gen: write meta-address: %v\n", err)
		return exitRuntime
	}

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{
		"name":          name,
		"keystore":      keystoreDir,
		"spending_file": spendingPath,
		"viewing_file":  viewingPath,
		"meta_file":     metaPath,
		"meta_address":  meta.String(),
	}); err != nil {
		fmt.Fprintf(stderr, "stealth gen: encode summary: %v\n", err)
		return exitRuntime
	}
	return exitOK
}

// writeSecret writes raw hex to path with 600 perms, no trailing
// newline. Refuses to write into a symlink (mitigates a class of
// keystore-takeover attacks where an attacker plants a symlink
// pointing to a writable location they control).
func writeSecret(path, hexBody string) error {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to write through symlink: %s", path)
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(hexBody); err != nil {
		return err
	}
	return f.Sync()
}

// defaultKeystoreDir is the per-user default; the user can override
// with --keystore. We put it under ~/.adamaton/wallet/stealth to
// distinguish from other (future) per-key directories.
func defaultKeystoreDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "./adamaton-wallet-stealth"
	}
	return filepath.Join(home, ".adamaton", "wallet", "stealth")
}

const stealthGenUsage = `adamaton-wallet stealth gen — generate a fresh stealth keypair

usage: adamaton-wallet stealth gen [--keystore <dir>] [--name <name>] [--force]

flags:
`
