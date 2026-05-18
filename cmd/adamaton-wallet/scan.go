package main

import (
	"bufio"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/stealth"
)

// runStealthScan handles `adamaton-wallet stealth scan`.
//
// Reads a JSONL stream of Announce-event records from stdin (or
// --input <file>), matches each one against the worker's
// (spending, viewing) keypair, and writes matches as JSON to stdout.
// The wire format mirrors what the future stealthmonitor daemon's
// /announcements endpoint will emit so the same scan loop runs
// against either feed.
//
// Per-line input shape:
//
//	{"scheme_id":1,"stealth_address":"0x...","caller":"0x...",
//	 "ephemeral_pubkey":"0x<66hex>","metadata":"0x<...hex>"}
//
// Per-match output shape:
//
//	{"stealth_address":"0x...","view_tag":"0xab",
//	 "spending_key":"0x<64hex>",
//	 "spending_address":"0x..."}     (== stealth_address; sanity check)
//
// All key/hex fields are lowercase with 0x prefix.
func runStealthScan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stealth scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		spendingPath string
		viewingPath  string
		inputPath    string
	)
	fs.StringVar(&spendingPath, "spending-key", "", "path to the worker's spending key (32-byte hex; from `stealth gen`)")
	fs.StringVar(&viewingPath, "viewing-key", "", "path to the worker's viewing key (32-byte hex; from `stealth gen`)")
	fs.StringVar(&inputPath, "input", "-", "JSONL file with Announce events; '-' for stdin")
	fs.Usage = func() {
		fmt.Fprint(stderr, stealthScanUsage)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	if spendingPath == "" || viewingPath == "" {
		fmt.Fprintln(stderr, "stealth scan: --spending-key and --viewing-key are required")
		return exitConfig
	}

	spending, err := readPrivateKey(spendingPath)
	if err != nil {
		fmt.Fprintf(stderr, "stealth scan: read spending key: %v\n", err)
		return exitConfig
	}
	viewing, err := readPrivateKey(viewingPath)
	if err != nil {
		fmt.Fprintf(stderr, "stealth scan: read viewing key: %v\n", err)
		return exitConfig
	}

	var input io.Reader
	if inputPath == "-" {
		input = os.Stdin
	} else {
		f, err := os.Open(inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "stealth scan: open --input %s: %v\n", inputPath, err)
			return exitConfig
		}
		defer f.Close()
		input = f
	}

	enc := json.NewEncoder(stdout)
	scanner := bufio.NewScanner(input)
	// Default Scanner buffer is 64K; bump for long metadata blobs.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var seen, matched int
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ev, err := parseAnnouncementJSON(line)
		if err != nil {
			fmt.Fprintf(stderr, "stealth scan: skip malformed event: %v\n", err)
			continue
		}
		seen++
		match, err := stealth.MatchAnnouncement(spending, viewing, ev)
		if err != nil {
			fmt.Fprintf(stderr, "stealth scan: event match error: %v\n", err)
			continue
		}
		if match == nil {
			continue
		}
		matched++
		if err := enc.Encode(matchJSON(*match)); err != nil {
			fmt.Fprintf(stderr, "stealth scan: encode match: %v\n", err)
			return exitRuntime
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(stderr, "stealth scan: read input: %v\n", err)
		return exitRuntime
	}
	fmt.Fprintf(stderr, "stealth scan: scanned %d events, matched %d\n", seen, matched)
	return exitOK
}

type announcementLine struct {
	SchemeID        uint8  `json:"scheme_id"`
	StealthAddress  string `json:"stealth_address"`
	Caller          string `json:"caller,omitempty"`
	EphemeralPubKey string `json:"ephemeral_pubkey"`
	Metadata        string `json:"metadata"`
}

func parseAnnouncementJSON(line string) (stealth.AnnouncementEvent, error) {
	var a announcementLine
	if err := json.Unmarshal([]byte(line), &a); err != nil {
		return stealth.AnnouncementEvent{}, fmt.Errorf("parse json: %w", err)
	}
	if a.SchemeID == 0 {
		// Default to scheme 0x01 if absent — the only one the
		// current build supports anyway.
		a.SchemeID = stealth.SchemeSECP256K1
	}
	if !common.IsHexAddress(a.StealthAddress) {
		return stealth.AnnouncementEvent{}, fmt.Errorf("stealth_address %q is not a valid 0x-address", a.StealthAddress)
	}
	ev := stealth.AnnouncementEvent{
		SchemeID:       a.SchemeID,
		StealthAddress: common.HexToAddress(a.StealthAddress),
	}
	if a.Caller != "" && common.IsHexAddress(a.Caller) {
		ev.Caller = common.HexToAddress(a.Caller)
	}
	epkHex := strings.TrimPrefix(a.EphemeralPubKey, "0x")
	epkBytes, err := hex.DecodeString(epkHex)
	if err != nil {
		return stealth.AnnouncementEvent{}, fmt.Errorf("ephemeral_pubkey hex: %w", err)
	}
	ev.EphemeralPubKey = epkBytes
	mdHex := strings.TrimPrefix(a.Metadata, "0x")
	if mdHex == "" {
		return stealth.AnnouncementEvent{}, fmt.Errorf("metadata is required (scheme 0x01: 1-byte view tag)")
	}
	mdBytes, err := hex.DecodeString(mdHex)
	if err != nil {
		return stealth.AnnouncementEvent{}, fmt.Errorf("metadata hex: %w", err)
	}
	ev.Metadata = mdBytes
	return ev, nil
}

func matchJSON(m stealth.MatchResult) map[string]any {
	spendingHex := hex.EncodeToString(crypto.FromECDSA(m.SpendingKey))
	return map[string]any{
		"stealth_address":  m.StealthAddress.Hex(),
		"view_tag":         fmt.Sprintf("0x%02x", m.ViewTag),
		"spending_key":     "0x" + spendingHex,
		"spending_address": crypto.PubkeyToAddress(m.SpendingKey.PublicKey).Hex(),
	}
}

// readPrivateKey reads a 32-byte hex private key from path. Refuses
// symlinks for the same reason gen.go refuses to write through them
// (keystore-takeover defence). Trims whitespace and optional 0x.
func readPrivateKey(path string) (*ecdsa.PrivateKey, error) {
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("refusing to read through symlink: %s", path)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := strings.TrimSpace(string(b))
	s = strings.TrimPrefix(s, "0x")
	k, err := crypto.HexToECDSA(s)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	return k, nil
}

const stealthScanUsage = `adamaton-wallet stealth scan — match Announce events against a worker keypair

usage: adamaton-wallet stealth scan --spending-key <path> --viewing-key <path> [--input <file>]

flags:
`
