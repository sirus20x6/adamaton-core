package main

import (
	"errors"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config mirrors the bootstrap.yaml schema defined in
// docs/p2p-plan/v1.0-part-C-bootstrap.md § 4. ETH amounts are kept as
// strings so YAML round-trips cleanly and we don't lose precision through
// float parsing; conversion happens via EthToWei / EthToGwei.
type Config struct {
	Chain         ChainConfig         `yaml:"chain"`
	Founder       FounderConfig       `yaml:"founder"`
	Genesis       GenesisConfig       `yaml:"genesis"`
	CreditPolicy  CreditPolicyConfig  `yaml:"credit_policy"`
	NetworkParams NetworkParamsConfig `yaml:"network_params"`
	Safe          SafeConfig          `yaml:"safe"`
}

type ChainConfig struct {
	RPC     string `yaml:"rpc"`
	ChainID int64  `yaml:"chain_id"`
}

type FounderConfig struct {
	Address string `yaml:"address"`
	// Exactly one of KeyEnv or KeyFile must be set when deploy/genesis run;
	// status only needs Address. The validator allows both empty.
	KeyEnv  string `yaml:"key_env,omitempty"`
	KeyFile string `yaml:"key_file,omitempty"`
}

type GenesisConfig struct {
	PremineEarnedScore int64  `yaml:"premine_earned_score"`
	PremineDonatedETH  string `yaml:"premine_donated_eth"`
	WorkingStakeETH    string `yaml:"working_stake_eth"`
}

type CreditPolicyConfig struct {
	PerNodeMaxETH    string `yaml:"per_node_max_eth"`
	TotalExposureETH string `yaml:"total_exposure_eth"`
}

type NetworkParamsConfig struct {
	MinIdentityCreationDonationETH string `yaml:"min_identity_creation_donation_eth"`
	NetworkTaxBps                  int64  `yaml:"network_tax_bps"`
	VerifierQuorum                 int64  `yaml:"verifier_quorum"`
}

type SafeConfig struct {
	Address string `yaml:"address"`
}

// addressRegex accepts 0x followed by exactly 40 hex characters.
var addressRegex = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)

// LoadConfig reads YAML from path, applies env-var overrides
// (P2P_BOOTSTRAP_RPC, P2P_BOOTSTRAP_FOUNDER), then validates.
func LoadConfig(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	dec := yaml.NewDecoder(strings.NewReader(string(raw)))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	if v := os.Getenv("P2P_BOOTSTRAP_RPC"); v != "" {
		cfg.Chain.RPC = v
	}
	if v := os.Getenv("P2P_BOOTSTRAP_FOUNDER"); v != "" {
		cfg.Founder.Address = v
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate enforces the Sybil invariant and other static rules. It is
// safe to call on a Config built by hand (used by tests).
func (c *Config) Validate() error {
	if c.Chain.RPC == "" {
		return errors.New("chain.rpc is required")
	}
	if c.Chain.ChainID == 0 {
		return errors.New("chain.chain_id is required")
	}
	if !addressRegex.MatchString(c.Founder.Address) {
		return fmt.Errorf("founder.address %q must be a 0x-prefixed 40-hex address", c.Founder.Address)
	}
	if c.Safe.Address != "" && !addressRegex.MatchString(c.Safe.Address) {
		return fmt.Errorf("safe.address %q must be a 0x-prefixed 40-hex address", c.Safe.Address)
	}

	premineDonated, err := EthToWei(c.Genesis.PremineDonatedETH)
	if err != nil {
		return fmt.Errorf("genesis.premine_donated_eth: %w", err)
	}
	if _, err := EthToWei(c.Genesis.WorkingStakeETH); err != nil {
		return fmt.Errorf("genesis.working_stake_eth: %w", err)
	}
	perNodeMax, err := EthToWei(c.CreditPolicy.PerNodeMaxETH)
	if err != nil {
		return fmt.Errorf("credit_policy.per_node_max_eth: %w", err)
	}
	if _, err := EthToWei(c.CreditPolicy.TotalExposureETH); err != nil {
		return fmt.Errorf("credit_policy.total_exposure_eth: %w", err)
	}
	minDonation, err := EthToWei(c.NetworkParams.MinIdentityCreationDonationETH)
	if err != nil {
		return fmt.Errorf("network_params.min_identity_creation_donation_eth: %w", err)
	}
	_ = premineDonated // used implicitly via parse; kept for clarity

	// Sybil invariant from v1-eth-foundation.md § "Suggested initial parameters":
	// MinIdentityCreationDonation must be >= 2 * perNodeMaxWei.
	twoPerNode := new(big.Int).Mul(perNodeMax, big.NewInt(2))
	if minDonation.Cmp(twoPerNode) < 0 {
		return fmt.Errorf(
			"sybil invariant violated: network_params.min_identity_creation_donation_eth (%s wei) "+
				"must be >= 2 * credit_policy.per_node_max_eth (2 * %s = %s wei)",
			minDonation.String(), perNodeMax.String(), twoPerNode.String())
	}

	if c.NetworkParams.NetworkTaxBps < 50 || c.NetworkParams.NetworkTaxBps > 500 {
		return fmt.Errorf("network_params.network_tax_bps %d outside allowed range [50, 500]", c.NetworkParams.NetworkTaxBps)
	}
	if c.NetworkParams.VerifierQuorum < 1 {
		return fmt.Errorf("network_params.verifier_quorum %d must be >= 1", c.NetworkParams.VerifierQuorum)
	}
	if c.Genesis.PremineEarnedScore < 0 {
		return fmt.Errorf("genesis.premine_earned_score %d must be non-negative", c.Genesis.PremineEarnedScore)
	}

	return nil
}

// weiPerEth = 10^18
var weiPerEth = func() *big.Int {
	w := new(big.Int)
	w.Exp(big.NewInt(10), big.NewInt(18), nil)
	return w
}()

// EthToWei converts a decimal ETH string ("1", "0.5", "0.001") to wei.
// Rejects negatives, exponent notation, and more than 18 decimal places.
func EthToWei(s string) (*big.Int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("empty eth amount")
	}
	if strings.HasPrefix(s, "-") {
		return nil, fmt.Errorf("negative eth amount %q not allowed", s)
	}
	if strings.ContainsAny(s, "eE") {
		return nil, fmt.Errorf("exponent notation %q not allowed (use decimal)", s)
	}
	parts := strings.SplitN(s, ".", 2)
	intPart := parts[0]
	fracPart := ""
	if len(parts) == 2 {
		fracPart = parts[1]
	}
	if intPart == "" {
		intPart = "0"
	}
	if len(fracPart) > 18 {
		return nil, fmt.Errorf("eth amount %q has more than 18 decimal places", s)
	}
	// Pad fractional part to 18 digits.
	fracPadded := fracPart + strings.Repeat("0", 18-len(fracPart))
	combined := intPart + fracPadded
	// Strip leading zeros so big.Int doesn't reject; "0" stays "0".
	combined = strings.TrimLeft(combined, "0")
	if combined == "" {
		combined = "0"
	}
	wei, ok := new(big.Int).SetString(combined, 10)
	if !ok {
		return nil, fmt.Errorf("eth amount %q is not a decimal number", s)
	}
	return wei, nil
}

// gweiPerEth = 10^9
var gweiPerEth = big.NewInt(1_000_000_000)

// EthToGwei converts a decimal ETH string to gwei (10^9 wei). Errors if
// the value can't be represented in an int64.
func EthToGwei(s string) (int64, error) {
	wei, err := EthToWei(s)
	if err != nil {
		return 0, err
	}
	// 1 gwei = 10^9 wei.
	weiPerGwei := big.NewInt(1_000_000_000)
	gwei := new(big.Int).Quo(wei, weiPerGwei)
	if !gwei.IsInt64() {
		return 0, fmt.Errorf("eth amount %q exceeds int64 gwei range", s)
	}
	// Disallow truncating sub-gwei dust: callers expect this to be exact.
	remainder := new(big.Int).Mod(wei, weiPerGwei)
	if remainder.Sign() != 0 {
		return 0, fmt.Errorf("eth amount %q has sub-gwei precision (use a whole gwei multiple)", s)
	}
	return gwei.Int64(), nil
}

// keep gweiPerEth referenced so future readers see the unit; the var is
// here in case a caller wants the raw scaling factor.
var _ = gweiPerEth
