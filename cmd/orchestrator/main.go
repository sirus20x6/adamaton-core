// Command orchestrator is a single-shot CLI driver for the v1.0/v1.1
// orchestrator state machine. It wires the eth-backed Ledger /
// Federation / Audit engines from p2p/eth, plugs in a deterministic
// HonestMock-style provider + reference computer, and submits ONE
// job through the full lifecycle:
//
//	rep-check → lockForJob → provider.Run → audit.ForceAudit →
//	  OnchainPoster.PostOutcome → (with --defer-settlement, return
//	  with SettlementPending=true and let finalize-bot settle in 24h)
//
// Intended use: smoke-testing a deployed v1.0 stack end-to-end.
// Single-node mode collapses publisher + worker + verifier into one
// EOA — pass --key-file containing a single 0x-prefixed hex key.
// Production deploys would split these roles across distinct keys.
//
// Usage:
//
//	orchestrator --rpc <wss-url> --chain-id <int> \
//	             --audit-address <0x...> --ledger-address <0x...> \
//	             --federation-address <0x...> [--registry-address <0x...>] \
//	             --key-file <path> \
//	             [--job-id <string>] [--job-value <usdc>] \
//	             [--job-precision fp16|fp32] [--job-payload <string>] \
//	             [--defer-settlement] [--grant-verifier-role] \
//	             [--audit-threshold <usdc>] [--dry-run]
//
// Default is --defer-settlement=true: the orchestrator returns after
// audit.PostOutcome, leaving the on-chain lock parked for the
// finalize-bot to settle once the dispute window closes.
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/sirus20x6/adamaton-core/p2p/audit"
	"github.com/sirus20x6/adamaton-core/p2p/eth"
	"github.com/sirus20x6/adamaton-core/p2p/iface"
	"github.com/sirus20x6/adamaton-core/p2p/orchestrator"
	"github.com/sirus20x6/adamaton-core/p2p/stealth"
	"github.com/sirus20x6/adamaton-core/p2p/types"
)

const (
	exitOK      = 0
	exitUsage   = 1
	exitConfig  = 2
	exitRuntime = 3

	defaultJobValueUSDC       = 1
	defaultStakeMultiplier    = 10.0
	defaultEmbeddingDim       = 8
	defaultAuditThresholdUSDC = 0 // 0 → force-audit every job
)

var addressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

type cliConfig struct {
	rpc                string
	chainID            int64
	auditAddr          common.Address
	ledgerAddr         common.Address
	federationAddr     common.Address
	registryAddr       common.Address
	key                *ecdsa.PrivateKey
	keyHex             string
	jobID              string
	jobValueUSDC       int64
	jobPrecision       types.Precision
	jobPayload         []byte
	deferSettlement    bool
	grantVerifierRole  bool
	auditThresholdUSDC int64
	dryRun             bool

	// Phase 8.2 stealth-payment opt-in. When non-empty, the orchestrator
	// turns on StealthMode and attaches the meta-address to the Job; the
	// orchestrator derives a one-time stealth address per submission +
	// calls Ledger.CommitStealth. Eventual settle (via finalize-bot)
	// transparently routes payment to the stealth address.
	stealthMeta []byte
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("orchestrator", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usage)
		fs.PrintDefaults()
	}

	var (
		rpc                string
		chainID            int64
		auditAddrFlag      string
		ledgerAddrFlag     string
		federationAddrFlag string
		registryAddrFlag   string
		keyFile            string
		keyEnv             string
		jobID              string
		jobValueUSDC       int64
		jobPrecision       string
		jobPayloadStr      string
		deferSettlement    bool
		grantVerifierRole  bool
		auditThresholdUSDC int64
		dryRun             bool
		stealthMetaArg     string
	)
	fs.StringVar(&rpc, "rpc", "", "RPC URL (required; ws:// or wss:// preferred for live event readback)")
	fs.Int64Var(&chainID, "chain-id", 0, "expected chain ID (required)")
	fs.StringVar(&auditAddrFlag, "audit-address", "", "Audit contract address (required)")
	fs.StringVar(&ledgerAddrFlag, "ledger-address", "", "Ledger contract address (required)")
	fs.StringVar(&federationAddrFlag, "federation-address", "", "Federation contract address (required)")
	fs.StringVar(&registryAddrFlag, "registry-address", "", "Registry contract address (optional, currently informational)")
	fs.StringVar(&keyFile, "key-file", "", "path to 0x-prefixed raw hex private key (single-node mode: publisher = worker = verifier)")
	fs.StringVar(&keyEnv, "key-env", "", "env var name holding the 0x-prefixed raw hex key (alternative to --key-file)")
	fs.StringVar(&jobID, "job-id", "", "job ID string (default: 'smoke-'+unix-timestamp)")
	fs.Int64Var(&jobValueUSDC, "job-value", defaultJobValueUSDC, "job value in USDC units (1 USDC = $1)")
	fs.StringVar(&jobPrecision, "job-precision", string(types.PrecisionFP32), "job precision: fp16 or fp32")
	fs.StringVar(&jobPayloadStr, "job-payload", "smoke", "raw payload string the worker provider hashes for the receipt")
	fs.BoolVar(&deferSettlement, "defer-settlement", true, "v1.1 mode: stop after audit posting, let finalize-bot drive settle (default true)")
	fs.BoolVar(&grantVerifierRole, "grant-verifier-role", false, "before submitting, call Audit.grantRole(VERIFIER_ROLE, signer). One-time setup; safe if already granted")
	fs.Int64Var(&auditThresholdUSDC, "audit-threshold", defaultAuditThresholdUSDC, "force-audit threshold in USDC (0 = always force-audit)")
	fs.BoolVar(&dryRun, "dry-run", false, "validate config + print resolved job spec, do not call Submit()")
	fs.StringVar(&stealthMetaArg, "stealth-meta", "", "Phase 8.2 stealth mode: meta-address (st:eth:0x… / 0x… / file path) of the recipient worker. When set, orchestrator enables StealthMode + derives a one-time stealth address per submission")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	cfg, err := resolveConfig(rpc, chainID, auditAddrFlag, ledgerAddrFlag, federationAddrFlag, registryAddrFlag,
		keyFile, keyEnv, jobID, jobValueUSDC, jobPrecision, jobPayloadStr,
		deferSettlement, grantVerifierRole, auditThresholdUSDC, dryRun, stealthMetaArg)
	if err != nil {
		fmt.Fprintf(stderr, "config error: %v\n", err)
		return exitConfig
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if cfg.dryRun {
		dumpResolved(stdout, cfg)
		return exitOK
	}

	client, err := eth.NewClient(ctx, cfg.rpc, big.NewInt(cfg.chainID), eth.ContractAddresses{
		Registry:   cfg.registryAddr,
		Ledger:     cfg.ledgerAddr,
		Federation: cfg.federationAddr,
		Audit:      cfg.auditAddr,
	})
	if err != nil {
		fmt.Fprintf(stderr, "eth client: %v\n", err)
		return exitRuntime
	}
	defer client.Close()

	signer, err := eth.NewSigner(cfg.keyHex, big.NewInt(cfg.chainID))
	if err != nil {
		fmt.Fprintf(stderr, "build signer: %v\n", err)
		return exitRuntime
	}

	founderAddr := crypto.PubkeyToAddress(cfg.key.PublicKey)
	founderNodeID := types.NodeID(strings.ToLower(founderAddr.Hex()))

	fmt.Fprintf(stderr, "orchestrator: starting; rpc=%s chain_id=%d signer=%s defer_settlement=%t\n",
		cfg.rpc, cfg.chainID, founderAddr.Hex(), cfg.deferSettlement)
	fmt.Fprintf(stderr, "orchestrator: contracts: audit=%s ledger=%s federation=%s registry=%s\n",
		cfg.auditAddr.Hex(), cfg.ledgerAddr.Hex(), cfg.federationAddr.Hex(), addrOrDash(cfg.registryAddr))

	if cfg.grantVerifierRole {
		if err := grantVerifierRoleOnchain(ctx, client, signer, founderAddr, stderr); err != nil {
			fmt.Fprintf(stderr, "grant verifier role: %v\n", err)
			return exitRuntime
		}
	}

	// Engines.
	ledEth := eth.NewLedger(client, signer)
	fedEth := eth.NewFederation(client, signer)

	auditAddrBytes := [20]byte(cfg.auditAddr)
	auditEng := audit.NewEngineWithSeed(42,
		audit.WithVerifierKey(cfg.key),
		audit.WithSigner(eth.NewAuditSigner(cfg.key)),
		audit.WithSigningDomain(big.NewInt(cfg.chainID), auditAddrBytes),
	)
	auditEng.SetOnchainPoster(eth.NewAuditPoster(client, signer))
	if err := auditEng.RegisterVerifier(founderNodeID, 1, ""); err != nil {
		fmt.Fprintf(stderr, "register verifier: %v\n", err)
		return exitRuntime
	}

	// Deterministic reference vector derived from the job ID so a
	// re-run with the same --job-id produces the same vector. The
	// stub provider returns the exact same vector → cosine similarity
	// is 1.0 → audit passes.
	vec := deriveReferenceVector(cfg.jobID, defaultEmbeddingDim)
	auditEng.SetReferenceComputer(&audit.MockRefComputer{EmbeddingValue: vec})

	prov := &stubProvider{vec: vec}

	orch := &orchestrator.Orchestrator{
		Ledger:     ledEth,
		Audit:      auditEng,
		Federation: fedEth,
		Provider:   prov,
		Config: orchestrator.OrchestratorConfig{
			StakeMultiplier: map[types.JobCategory]float64{
				types.JobEmbedding: defaultStakeMultiplier,
				types.JobRerank:    defaultStakeMultiplier,
			},
			HighValueAuditThreshold: types.USDC * types.Money(cfg.auditThresholdUSDC),
			DeferSettlement:         cfg.deferSettlement,
			StealthMode:             len(cfg.stealthMeta) > 0,
		},
	}

	job := types.Job{
		ID:                 types.JobID(cfg.jobID),
		Category:           types.JobEmbedding,
		Model:              "BGE-M3",
		Precision:          cfg.jobPrecision,
		Payload:            cfg.jobPayload,
		Value:              types.USDC * types.Money(cfg.jobValueUSDC),
		OfferedAt:          time.Now(),
		Publisher:          founderNodeID,
		Worker:             founderNodeID,
		StealthMetaAddress: cfg.stealthMeta,
	}

	fmt.Fprintf(stderr, "orchestrator: submitting job_id=%s value=%d category=%s precision=%s\n",
		job.ID, job.Value, job.Category, job.Precision)

	outcome, err := orch.Submit(job)
	if err != nil {
		fmt.Fprintf(stderr, "orchestrator: submit failed: %v\n", err)
		// Print the partial outcome anyway — useful for triage.
		_ = json.NewEncoder(stdout).Encode(outcomeJSON(outcome, err))
		return exitRuntime
	}

	fmt.Fprintf(stderr, "orchestrator: submit done; settlement_pending=%t paid=%d slashed=%d audit_pass=%t\n",
		outcome.SettlementPending, outcome.PaidToWorker, outcome.Slashed, outcome.Audit != nil && outcome.Audit.Pass)

	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(outcomeJSON(outcome, nil)); err != nil {
		fmt.Fprintf(stderr, "encode outcome: %v\n", err)
		return exitRuntime
	}
	return exitOK
}

// grantVerifierRoleOnchain calls Audit.grantRole(VERIFIER_ROLE, signer)
// once. If the role is already granted the contract reverts cheaply;
// we report the revert as a warning and continue.
func grantVerifierRoleOnchain(
	ctx context.Context,
	client *eth.Client,
	signer *eth.Signer,
	target common.Address,
	logw io.Writer,
) error {
	auditContract, err := client.Audit()
	if err != nil {
		return fmt.Errorf("bind audit: %w", err)
	}
	role, err := auditContract.VERIFIERROLE(&bind.CallOpts{Context: ctx})
	if err != nil {
		return fmt.Errorf("read VERIFIER_ROLE: %w", err)
	}
	has, err := auditContract.HasRole(&bind.CallOpts{Context: ctx}, role, target)
	if err != nil {
		return fmt.Errorf("hasRole(VERIFIER_ROLE): %w", err)
	}
	if has {
		fmt.Fprintf(logw, "orchestrator: VERIFIER_ROLE already granted to %s; skip\n", target.Hex())
		return nil
	}
	opts, err := signer.TransactOpts(ctx, client.RPC())
	if err != nil {
		return fmt.Errorf("transact opts: %w", err)
	}
	tx, err := auditContract.GrantRole(opts, role, target)
	if err != nil {
		return fmt.Errorf("grantRole(VERIFIER_ROLE): %w", err)
	}
	fmt.Fprintf(logw, "orchestrator: grantRole(VERIFIER_ROLE) tx=%s; waiting for receipt\n", tx.Hash().Hex())
	if _, err := signer.WaitMined(ctx, client.RPC(), tx); err != nil {
		return fmt.Errorf("wait grantRole: %w", err)
	}
	fmt.Fprintf(logw, "orchestrator: VERIFIER_ROLE granted to %s\n", target.Hex())
	return nil
}

// stubProvider is the v1.0 single-node smoke provider: it returns a
// fixed embedding for every job. The audit's MockRefComputer is
// configured with the same vector, so cosine similarity is always
// 1.0 — the audit passes cleanly. Real production providers compute
// embeddings from job.Payload.
type stubProvider struct {
	vec []float32
}

func (s *stubProvider) Quote(job types.Job) (types.Money, bool) {
	return job.Value, true
}

func (s *stubProvider) Run(job types.Job) (types.JobReceipt, error) {
	return types.JobReceipt{
		JobID:  job.ID,
		Worker: job.Worker,
		Output: audit.SerializeEmbedding(s.vec),
		DoneAt: time.Now(),
	}, nil
}

var _ iface.ComputeProvider = (*stubProvider)(nil)

// deriveReferenceVector hashes the jobID to produce a deterministic
// embedding. Two CLI invocations with the same --job-id will produce
// identical vectors (useful when re-running a failed smoke without
// shifting the audit's reference point). Each f32 component is
// derived from a 4-byte slice of the SHA-256 digest scaled to
// [-1.0, 1.0].
func deriveReferenceVector(jobID string, dim int) []float32 {
	h := sha256.Sum256([]byte(jobID))
	out := make([]float32, dim)
	for i := 0; i < dim; i++ {
		// Spread sha256's 32 bytes across `dim` components by
		// modulo'ing the start index. dim=8 → start byte 0,4,8,...,28.
		start := (i * 4) % 32
		u := uint32(h[start])<<24 | uint32(h[start+1])<<16 | uint32(h[start+2])<<8 | uint32(h[start+3])
		// Map to [-1.0, 1.0).
		out[i] = float32(int32(u)) / float32(1<<31) * 1.0
		// Ensure no zero vectors (cosine similarity of all-zero is
		// undefined). Floor magnitude at 0.1.
		if out[i] > -0.1 && out[i] < 0.1 {
			out[i] = 0.1
		}
	}
	return out
}

// outcomeJSON flattens orchestrator.Outcome (which has non-JSON-friendly
// fields like time.Time on the Job) into a stable schema for shell
// consumers.
type outcomeJSONShape struct {
	JobID             string  `json:"job_id"`
	SettlementPending bool    `json:"settlement_pending"`
	AuditPass         bool    `json:"audit_pass"`
	AuditSimilarity   float64 `json:"audit_similarity,omitempty"`
	AuditSeverity     float64 `json:"audit_severity,omitempty"`
	PaidToWorker      int64   `json:"paid_to_worker"`
	Slashed           int64   `json:"slashed"`
	SlashFraction     float64 `json:"slash_fraction"`
	CreditConsumed    int64   `json:"credit_consumed_wei"`
	CreditRepaid      int64   `json:"credit_repaid_wei"`
	IdentityMinted    bool    `json:"identity_minted"`
	Error             string  `json:"error,omitempty"`
}

func outcomeJSON(o orchestrator.Outcome, submitErr error) outcomeJSONShape {
	out := outcomeJSONShape{
		JobID:             string(o.Job.ID),
		SettlementPending: o.SettlementPending,
		PaidToWorker:      int64(o.PaidToWorker),
		Slashed:           int64(o.Slashed),
		SlashFraction:     o.SlashFraction,
		CreditConsumed:    int64(o.CreditConsumed),
		CreditRepaid:      int64(o.CreditRepaid),
		IdentityMinted:    o.IdentityMinted,
	}
	if o.Audit != nil {
		out.AuditPass = o.Audit.Pass
		out.AuditSimilarity = o.Audit.Similarity
		out.AuditSeverity = o.Audit.Severity
	}
	switch {
	case submitErr != nil:
		out.Error = submitErr.Error()
	case o.Error != nil:
		out.Error = o.Error.Error()
	}
	return out
}

func dumpResolved(w io.Writer, cfg *cliConfig) {
	fmt.Fprintf(w, "resolved config:\n")
	fmt.Fprintf(w, "  rpc:                 %s\n", cfg.rpc)
	fmt.Fprintf(w, "  chain_id:            %d\n", cfg.chainID)
	fmt.Fprintf(w, "  audit:               %s\n", cfg.auditAddr.Hex())
	fmt.Fprintf(w, "  ledger:              %s\n", cfg.ledgerAddr.Hex())
	fmt.Fprintf(w, "  federation:          %s\n", cfg.federationAddr.Hex())
	fmt.Fprintf(w, "  registry:            %s\n", addrOrDash(cfg.registryAddr))
	fmt.Fprintf(w, "  signer:              %s\n", crypto.PubkeyToAddress(cfg.key.PublicKey).Hex())
	fmt.Fprintf(w, "  job_id:              %s\n", cfg.jobID)
	fmt.Fprintf(w, "  job_value_usdc:      %d\n", cfg.jobValueUSDC)
	fmt.Fprintf(w, "  job_precision:       %s\n", cfg.jobPrecision)
	fmt.Fprintf(w, "  job_payload_bytes:   %d\n", len(cfg.jobPayload))
	fmt.Fprintf(w, "  defer_settlement:    %t\n", cfg.deferSettlement)
	fmt.Fprintf(w, "  grant_verifier_role: %t\n", cfg.grantVerifierRole)
	fmt.Fprintf(w, "  audit_threshold_usdc:%d\n", cfg.auditThresholdUSDC)
	fmt.Fprintf(w, "  dry_run:             %t\n", cfg.dryRun)
}

func addrOrDash(a common.Address) string {
	if a == (common.Address{}) {
		return "-"
	}
	return a.Hex()
}

func resolveConfig(
	rpc string,
	chainID int64,
	auditAddrFlag, ledgerAddrFlag, federationAddrFlag, registryAddrFlag string,
	keyFile, keyEnv string,
	jobID string,
	jobValueUSDC int64,
	jobPrecision string,
	jobPayloadStr string,
	deferSettlement, grantVerifierRole bool,
	auditThresholdUSDC int64,
	dryRun bool,
	stealthMetaArg string,
) (*cliConfig, error) {
	cfg := &cliConfig{
		rpc:                rpc,
		chainID:            chainID,
		deferSettlement:    deferSettlement,
		grantVerifierRole:  grantVerifierRole,
		auditThresholdUSDC: auditThresholdUSDC,
		dryRun:             dryRun,
		jobValueUSDC:       jobValueUSDC,
		jobPayload:         []byte(jobPayloadStr),
	}

	if cfg.rpc == "" {
		return nil, errors.New("--rpc is required")
	}
	if cfg.chainID == 0 {
		return nil, errors.New("--chain-id is required and must be non-zero")
	}
	for _, p := range []struct {
		name string
		src  string
		dst  *common.Address
		req  bool
	}{
		{"--audit-address", auditAddrFlag, &cfg.auditAddr, true},
		{"--ledger-address", ledgerAddrFlag, &cfg.ledgerAddr, true},
		{"--federation-address", federationAddrFlag, &cfg.federationAddr, true},
		{"--registry-address", registryAddrFlag, &cfg.registryAddr, false},
	} {
		if p.src == "" {
			if p.req {
				return nil, fmt.Errorf("%s is required", p.name)
			}
			continue
		}
		if !addressRegex.MatchString(p.src) {
			return nil, fmt.Errorf("%s %q must be 0x-prefixed 40-hex", p.name, p.src)
		}
		*p.dst = common.HexToAddress(p.src)
	}

	switch {
	case keyFile != "" && keyEnv != "":
		return nil, errors.New("--key-file and --key-env are mutually exclusive")
	case keyFile == "" && keyEnv == "":
		return nil, errors.New("exactly one of --key-file or --key-env is required")
	}
	var rawKey string
	if keyFile != "" {
		b, err := os.ReadFile(keyFile)
		if err != nil {
			return nil, fmt.Errorf("read --key-file %s: %w", keyFile, err)
		}
		rawKey = strings.TrimSpace(string(b))
	} else {
		rawKey = strings.TrimSpace(os.Getenv(keyEnv))
		if rawKey == "" {
			return nil, fmt.Errorf("--key-env %q is empty or unset", keyEnv)
		}
	}
	key, err := crypto.HexToECDSA(strings.TrimPrefix(rawKey, "0x"))
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	cfg.key = key
	cfg.keyHex = rawKey

	if jobID == "" {
		jobID = fmt.Sprintf("smoke-%d", time.Now().UTC().Unix())
	}
	cfg.jobID = jobID

	switch jobPrecision {
	case string(types.PrecisionFP16):
		cfg.jobPrecision = types.PrecisionFP16
	case string(types.PrecisionFP32):
		cfg.jobPrecision = types.PrecisionFP32
	default:
		return nil, fmt.Errorf("--job-precision %q must be fp16 or fp32", jobPrecision)
	}

	if cfg.jobValueUSDC <= 0 {
		return nil, fmt.Errorf("--job-value must be > 0, got %d", cfg.jobValueUSDC)
	}
	if cfg.auditThresholdUSDC < 0 {
		return nil, fmt.Errorf("--audit-threshold must be >= 0, got %d", cfg.auditThresholdUSDC)
	}

	if stealthMetaArg != "" {
		// Accept either an inline string (st:eth:0x..., 0x..., or bare
		// 132-hex) or a path to a file containing one. ParseMetaAddress
		// validates the shape either way.
		raw, err := loadStealthMetaArg(stealthMetaArg)
		if err != nil {
			return nil, fmt.Errorf("--stealth-meta: %w", err)
		}
		meta, err := stealth.ParseMetaAddress(raw)
		if err != nil {
			return nil, fmt.Errorf("--stealth-meta: %w", err)
		}
		// Store as raw 66-byte form so the orchestrator's commit path
		// can pass it through Job.StealthMetaAddress directly.
		cfg.stealthMeta = meta.Bytes()
	}
	return cfg, nil
}

func loadStealthMetaArg(arg string) (string, error) {
	if strings.HasPrefix(arg, stealth.MetaAddressPrefix) || strings.HasPrefix(arg, "0x") {
		return strings.TrimSpace(arg), nil
	}
	// Inline raw hex (132 chars)?
	if len(strings.TrimSpace(arg)) == stealth.MetaAddressLen*2 {
		return strings.TrimSpace(arg), nil
	}
	b, err := os.ReadFile(arg)
	if err != nil {
		return "", fmt.Errorf("read meta-address %s: %w", arg, err)
	}
	return strings.TrimSpace(string(b)), nil
}

const usage = `orchestrator — single-shot v1.0/v1.1 job lifecycle driver

usage: orchestrator [flags]

flags:
`
