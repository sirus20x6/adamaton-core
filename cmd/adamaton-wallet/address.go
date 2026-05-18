package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sirus20x6/adamaton-core/p2p/stealth"
)

// runStealthAddress handles `adamaton-wallet stealth address`.
//
// Publisher-side: derive a one-time stealth address from a recipient
// meta-address. Returns the stealth address + ephemeral pubkey + view
// tag — everything the publisher needs to (a) send funds to the
// stealth address and (b) emit a StealthAnnouncer.Announce event so
// the recipient can scan + recover.
//
// Reads the meta-address from --meta (file path OR inline "st:eth:0x..."
// string). stdout is the JSON output.
func runStealthAddress(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stealth address", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		metaArg  string
		extraHex string
	)
	fs.StringVar(&metaArg, "meta", "", "recipient meta-address: a file path OR an inline 'st:eth:0x<132-hex>' / '0x<132-hex>' / '<132-hex>' string")
	fs.StringVar(&extraHex, "metadata-extra", "", "additional bytes appended after the view-tag byte in the Announce metadata field (hex, optional)")
	fs.Usage = func() {
		fmt.Fprint(stderr, stealthAddressUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	if metaArg == "" {
		fmt.Fprintln(stderr, "stealth address: --meta is required")
		return exitConfig
	}

	metaStr, err := loadMetaArg(metaArg)
	if err != nil {
		fmt.Fprintf(stderr, "stealth address: %v\n", err)
		return exitConfig
	}
	meta, err := stealth.ParseMetaAddress(metaStr)
	if err != nil {
		fmt.Fprintf(stderr, "stealth address: parse meta-address: %v\n", err)
		return exitConfig
	}

	var extra []byte
	if extraHex != "" {
		clean := strings.TrimPrefix(extraHex, "0x")
		extra, err = hex.DecodeString(clean)
		if err != nil {
			fmt.Fprintf(stderr, "stealth address: --metadata-extra must be hex: %v\n", err)
			return exitConfig
		}
	}

	ann, err := stealth.DeriveStealthAddress(meta)
	if err != nil {
		fmt.Fprintf(stderr, "stealth address: derive: %v\n", err)
		return exitRuntime
	}

	// Compose the on-chain metadata blob: view tag first, then any
	// user-supplied extras. Workers scan with the first byte as the
	// short-circuit gate; the rest is application-defined (jobId,
	// amount-hint, etc.).
	metadata := append([]byte{ann.ViewTag}, extra...)

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{
		"scheme_id":        stealth.SchemeSECP256K1,
		"stealth_address":  ann.StealthAddress.Hex(),
		"ephemeral_pubkey": "0x" + hex.EncodeToString(ann.EphemeralPubKey),
		"view_tag":         fmt.Sprintf("0x%02x", ann.ViewTag),
		"metadata":         "0x" + hex.EncodeToString(metadata),
	}); err != nil {
		fmt.Fprintf(stderr, "stealth address: encode: %v\n", err)
		return exitRuntime
	}
	return exitOK
}

// loadMetaArg accepts either an inline meta-address string or a path
// to a file containing one. We treat anything beginning with
// "st:eth:" or "0x" as inline; otherwise we try the file first and
// fall through to literal-string interpretation. Lenient by design:
// shell users paste meta-addresses directly all the time.
func loadMetaArg(arg string) (string, error) {
	if strings.HasPrefix(arg, stealth.MetaAddressPrefix) || strings.HasPrefix(arg, "0x") {
		return strings.TrimSpace(arg), nil
	}
	b, err := os.ReadFile(arg)
	if err == nil {
		return strings.TrimSpace(string(b)), nil
	}
	// Not a file; could still be raw hex.
	if len(arg) == stealth.MetaAddressLen*2 {
		return strings.TrimSpace(arg), nil
	}
	return "", fmt.Errorf("read --meta: %w", err)
}

const stealthAddressUsage = `adamaton-wallet stealth address — derive a one-time stealth address

usage: adamaton-wallet stealth address --meta <file-or-string> [--metadata-extra <hex>]

flags:
`
