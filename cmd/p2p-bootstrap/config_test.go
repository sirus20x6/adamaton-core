package main

import (
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// validYAML returns a minimal-but-complete config that passes Validate.
// Tests mutate it by string-replacing single fields, which keeps the diff
// per-case tiny.
func validYAML() string {
	return `chain:
  rpc: "http://localhost:8545"
  chain_id: 31337
founder:
  address: "0x1234567890abcdef1234567890ABCDEF12345678"
  key_env: "FOUNDER_PRIVATE_KEY"
genesis:
  premine_earned_score: 100
  premine_donated_eth: "1"
  working_stake_eth: "5"
credit_policy:
  per_node_max_eth: "0.005"
  total_exposure_eth: "1"
network_params:
  min_identity_creation_donation_eth: "0.01"
  network_tax_bps: 100
  verifier_quorum: 2
safe:
  address: "0xabcdefABCDEF1234567890abcdef1234567890ab"
`
}

func writeTemp(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "bootstrap.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	return p
}

func TestLoadConfig_HappyPath(t *testing.T) {
	p := writeTemp(t, validYAML())
	cfg, err := LoadConfig(p)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Chain.ChainID != 31337 {
		t.Errorf("chain id = %d, want 31337", cfg.Chain.ChainID)
	}
	if cfg.Founder.Address != "0x1234567890abcdef1234567890ABCDEF12345678" {
		t.Errorf("founder addr = %s", cfg.Founder.Address)
	}
	if cfg.NetworkParams.VerifierQuorum != 2 {
		t.Errorf("quorum = %d, want 2", cfg.NetworkParams.VerifierQuorum)
	}
}

func TestLoadConfig_SybilInvariantViolation(t *testing.T) {
	// 0.01 ETH per-node max with 0.01 ETH min donation: 0.01 * 2 = 0.02 > 0.01.
	body := strings.Replace(validYAML(), `per_node_max_eth: "0.005"`, `per_node_max_eth: "0.01"`, 1)
	p := writeTemp(t, body)
	_, err := LoadConfig(p)
	if err == nil {
		t.Fatal("expected sybil invariant error, got nil")
	}
	if !strings.Contains(err.Error(), "sybil invariant") {
		t.Errorf("expected sybil invariant in error, got: %v", err)
	}
}

func TestLoadConfig_MissingRPC(t *testing.T) {
	body := strings.Replace(validYAML(), `rpc: "http://localhost:8545"`, `rpc: ""`, 1)
	p := writeTemp(t, body)
	if _, err := LoadConfig(p); err == nil || !strings.Contains(err.Error(), "chain.rpc") {
		t.Fatalf("expected chain.rpc error, got: %v", err)
	}
}

func TestLoadConfig_InvalidBps(t *testing.T) {
	body := strings.Replace(validYAML(), `network_tax_bps: 100`, `network_tax_bps: 600`, 1)
	p := writeTemp(t, body)
	if _, err := LoadConfig(p); err == nil || !strings.Contains(err.Error(), "network_tax_bps") {
		t.Fatalf("expected bps error, got: %v", err)
	}
}

func TestLoadConfig_QuorumZero(t *testing.T) {
	body := strings.Replace(validYAML(), `verifier_quorum: 2`, `verifier_quorum: 0`, 1)
	p := writeTemp(t, body)
	if _, err := LoadConfig(p); err == nil || !strings.Contains(err.Error(), "verifier_quorum") {
		t.Fatalf("expected quorum error, got: %v", err)
	}
}

func TestLoadConfig_BadFounderAddress(t *testing.T) {
	body := strings.Replace(validYAML(),
		`address: "0x1234567890abcdef1234567890ABCDEF12345678"`,
		`address: "1234567890abcdef1234567890ABCDEF12345678"`, 1)
	p := writeTemp(t, body)
	if _, err := LoadConfig(p); err == nil || !strings.Contains(err.Error(), "founder.address") {
		t.Fatalf("expected founder.address error, got: %v", err)
	}
}

func TestLoadConfig_EnvVarOverride(t *testing.T) {
	t.Setenv("P2P_BOOTSTRAP_RPC", "http://override:1234")
	t.Setenv("P2P_BOOTSTRAP_FOUNDER", "0xAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	p := writeTemp(t, validYAML())
	cfg, err := LoadConfig(p)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Chain.RPC != "http://override:1234" {
		t.Errorf("RPC override not applied: %s", cfg.Chain.RPC)
	}
	if cfg.Founder.Address != "0xAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" {
		t.Errorf("founder override not applied: %s", cfg.Founder.Address)
	}
}

func TestEthToWei(t *testing.T) {
	cases := []struct {
		in   string
		want string // decimal wei
	}{
		{"1", "1000000000000000000"},
		{"0.5", "500000000000000000"},
		{"0.001", "1000000000000000"},
		{"0", "0"},
		{"1.5", "1500000000000000000"},
		{"0.000000000000000001", "1"}, // 1 wei
	}
	for _, c := range cases {
		c := c
		t.Run(c.in, func(t *testing.T) {
			got, err := EthToWei(c.in)
			if err != nil {
				t.Fatalf("EthToWei(%q): %v", c.in, err)
			}
			want, _ := new(big.Int).SetString(c.want, 10)
			if got.Cmp(want) != 0 {
				t.Errorf("EthToWei(%q) = %s, want %s", c.in, got.String(), c.want)
			}
		})
	}
}

func TestEthToWei_Errors(t *testing.T) {
	bad := []string{
		"",
		"-1",
		"1e18",
		"abc",
		"1.0000000000000000001", // 19 decimal places
	}
	for _, s := range bad {
		s := s
		t.Run(s, func(t *testing.T) {
			if _, err := EthToWei(s); err == nil {
				t.Errorf("EthToWei(%q) returned nil error", s)
			}
		})
	}
}

func TestEthToGwei(t *testing.T) {
	g, err := EthToGwei("1")
	if err != nil {
		t.Fatalf("EthToGwei(1): %v", err)
	}
	if g != 1_000_000_000 {
		t.Errorf("EthToGwei(1) = %d, want 1e9", g)
	}
	g, err = EthToGwei("0.000000001")
	if err != nil {
		t.Fatalf("EthToGwei(1 gwei): %v", err)
	}
	if g != 1 {
		t.Errorf("EthToGwei(0.000000001) = %d, want 1", g)
	}
	// Sub-gwei dust should be rejected.
	if _, err := EthToGwei("0.0000000001"); err == nil {
		t.Error("expected sub-gwei dust error")
	}
}

func TestLoadConfig_UnknownField(t *testing.T) {
	// yaml.v3's KnownFields(true) catches typos in the schema.
	body := validYAML() + "\nunknown_top_level: true\n"
	p := writeTemp(t, body)
	if _, err := LoadConfig(p); err == nil {
		t.Fatal("expected unknown-field error, got nil")
	}
}

func TestLoadConfig_NegativePremineScore(t *testing.T) {
	body := strings.Replace(validYAML(), `premine_earned_score: 100`, `premine_earned_score: -1`, 1)
	p := writeTemp(t, body)
	if _, err := LoadConfig(p); err == nil || !strings.Contains(err.Error(), "premine_earned_score") {
		t.Fatalf("expected premine_earned_score error, got: %v", err)
	}
}
