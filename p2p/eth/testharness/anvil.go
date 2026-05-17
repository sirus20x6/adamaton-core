package testharness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/sirus20x6/adamaton-core/p2p/eth"
)

// AnvilOpts configures a local Anvil chain spawn.
//
// Port 0 means StartAnvil picks a free TCP port. BlockTime "" means instant
// blocks (the default Anvil mode where every transaction mines its own
// block). ExtraArgs are appended verbatim to the anvil command line for
// callers that need to enable forking, fork-block pinning, etc.
type AnvilOpts struct {
	Port      int
	BlockTime string
	PrintLogs bool
	ExtraArgs []string
}

// Account is one of Anvil's deterministic dev accounts.
//
// Hex strings (rather than common.Address / *ecdsa.PrivateKey) keep the
// harness free of a go-ethereum dependency; Part B's adapter handles the
// crypto conversions when it consumes these.
type Account struct {
	Address       string
	PrivateKeyHex string
	BalanceETH    float64
}

// AccountSet is the per-test allocation of Anvil's 10 deterministic dev
// accounts. Founder = index 0; Workers = indexes 1-3; Publishers = indexes
// 4-5. Indexes 6-9 are reserved for ad-hoc test use (see Anvil.AllAccounts).
type AccountSet struct {
	Founder    Account
	Workers    []Account
	Publishers []Account
}

// Anvil is a running local L2 chain plus the contract addresses (once
// Deploy has been called) and dev-account allocation it was started with.
type Anvil struct {
	URL       string
	ChainID   int64
	Cmd       *exec.Cmd
	Contracts eth.ContractAddresses
	Accounts  AccountSet

	opts   AnvilOpts
	logBuf *bytes.Buffer

	stopOnce sync.Once
	stopErr  error
	waitCh   chan error
	all      []Account
}

// defaultAnvilAccounts are the 10 well-known accounts derived from Anvil's
// canonical dev mnemonic ("test test test test test test test test test
// test test junk"). Addresses and keys are public and stable; they are
// reproduced in the Foundry book and in every Foundry release.
var defaultAnvilAccounts = []Account{
	{
		Address:       "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
		PrivateKeyHex: "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
		PrivateKeyHex: "0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0x3C44CdDdB6a900fa2b585dd299e03d12FA4293BC",
		PrivateKeyHex: "0x5de4111afa1a4b94908f83103eb1f1706367c2e68ca870fc3fb9a804cdab365a",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0x90F79bf6EB2c4f870365E785982E1f101E93b906",
		PrivateKeyHex: "0x7c852118294e51e653712a81e05800f419141751be58f605c371e15141b007a6",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0x15d34AAf54267DB7D7c367839AAf71A00a2C6A65",
		PrivateKeyHex: "0x47e179ec197488593b187f80a00eb0da91f1b9d0b13f8733639f19c30a34926a",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0x9965507D1a55bcC2695C58ba16FB37d819B0A4dc",
		PrivateKeyHex: "0x8b3a350cf5c34c9194ca85829a2df0ec3153be0318b5e2d3348e872092edffba",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0x976EA74026E726554dB657fA54763abd0C3a0aa9",
		PrivateKeyHex: "0x92db14e403b83dfe3df233f83dfa3a0d7096f21ca9b0d6d6b8d88b2b4ec1564e",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0x14dC79964da2C08b23698B3D3cc7Ca32193d9955",
		PrivateKeyHex: "0x4bbbf85ce3377467afe5d46f804f221813b2bb87f24d81f60f1fcdbf7cbf4356",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0x23618e81E3f5cdF7f54C3d65f7FBc0aBf5B21E8f",
		PrivateKeyHex: "0xdbda1821b80551c9d65939329250298aa3472ba22feea921c0cf5d620ea67b97",
		BalanceETH:    10000.0,
	},
	{
		Address:       "0xa0Ee7A142d267C1f36714E4a8F75612F20a79720",
		PrivateKeyHex: "0x2a871d0798f97d79848a013d4936a73bf4cc922c825d33c1cf7073dff6d409c6",
		BalanceETH:    10000.0,
	},
}

func defaultAccountSet() AccountSet {
	return AccountSet{
		Founder:    defaultAnvilAccounts[0],
		Workers:    append([]Account(nil), defaultAnvilAccounts[1:4]...),
		Publishers: append([]Account(nil), defaultAnvilAccounts[4:6]...),
	}
}

// StartAnvil spawns a local Anvil chain and waits up to ~10 seconds for it
// to start answering eth_chainId. The returned *Anvil is wired into
// t.Cleanup; tests should not need to call Stop explicitly.
//
// If anvil is not on PATH, the test is skipped (NOT failed) so that the
// harness's own unit-test suite can pass on developer boxes without Foundry
// installed. Any other startup failure (bind error, RPC handshake timeout,
// process exit) calls t.Fatal.
func StartAnvil(t *testing.T, opts AnvilOpts) *Anvil {
	t.Helper()

	if _, err := exec.LookPath("anvil"); err != nil {
		t.Skipf("anvil not found on PATH; install Foundry (foundryup) to enable: %v", err)
	}

	port := opts.Port
	if port == 0 {
		p, err := pickFreePort()
		if err != nil {
			t.Fatalf("pick free port: %v", err)
		}
		port = p
	}

	args := []string{
		"--port", strconv.Itoa(port),
		"--chain-id", "31337",
	}
	if opts.BlockTime != "" {
		args = append(args, "--block-time", opts.BlockTime)
	}
	args = append(args, opts.ExtraArgs...)

	cmd := exec.Command("anvil", args...)
	buf := &bytes.Buffer{}
	cmd.Stdout = buf
	cmd.Stderr = buf
	// Put anvil in its own process group so we can signal the whole tree.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		t.Fatalf("start anvil: %v", err)
	}

	a := &Anvil{
		URL:      fmt.Sprintf("http://127.0.0.1:%d", port),
		ChainID:  31337,
		Cmd:      cmd,
		Accounts: defaultAccountSet(),
		opts:     opts,
		logBuf:   buf,
		waitCh:   make(chan error, 1),
		all:      append([]Account(nil), defaultAnvilAccounts...),
	}

	// Reap the process in the background so Stop's wait completes.
	go func() {
		a.waitCh <- cmd.Wait()
	}()

	// Cleanup runs before t.Failed is evaluated for child tests but after the
	// current test body returns; that is the right moment to dump logs.
	t.Cleanup(func() {
		_ = a.Stop()
		if t.Failed() || opts.PrintLogs {
			t.Logf("anvil output (last 8k):\n%s", tailString(buf.String(), 8192))
		}
	})

	// Wait for the RPC to come up.
	deadline := time.Now().Add(10 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		// Has the process died early?
		select {
		case werr := <-a.waitCh:
			_ = werr
			t.Fatalf("anvil exited before becoming ready; output:\n%s", tailString(buf.String(), 4096))
		default:
		}
		id, err := a.ChainIDRPC()
		if err == nil {
			if id != a.ChainID {
				_ = a.Stop()
				t.Fatalf("anvil reported chain id %d, expected %d", id, a.ChainID)
			}
			return a
		}
		lastErr = err
		time.Sleep(100 * time.Millisecond)
	}

	_ = a.Stop()
	t.Fatalf("anvil did not become ready within 10s; last err: %v; output:\n%s", lastErr, tailString(buf.String(), 4096))
	return nil // unreachable
}

// AllAccounts returns a copy of all 10 deterministic Anvil dev accounts.
// Tests that need accounts beyond the Founder/Workers/Publishers
// allocation should index into this slice (indexes 6-9 are reserved for
// caller use; indexes 0-5 are also in AccountSet but exposed here for
// completeness).
func (a *Anvil) AllAccounts() []Account {
	out := make([]Account, len(a.all))
	copy(out, a.all)
	return out
}

// ChainIDRPC performs a JSON-RPC eth_chainId call against the chain at
// a.URL. Used internally by StartAnvil's readiness loop; exported because
// it is also the smallest possible smoke test.
func (a *Anvil) ChainIDRPC() (int64, error) {
	body := strings.NewReader(`{"jsonrpc":"2.0","method":"eth_chainId","params":[],"id":1}`)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.URL, body)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	var out struct {
		Result string `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return 0, fmt.Errorf("decode eth_chainId response %q: %w", string(raw), err)
	}
	if out.Error != nil {
		return 0, fmt.Errorf("eth_chainId rpc error: %s", out.Error.Message)
	}
	hex := strings.TrimPrefix(out.Result, "0x")
	if hex == "" {
		return 0, fmt.Errorf("empty chain id in response: %q", string(raw))
	}
	id, err := strconv.ParseInt(hex, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("parse chain id %q: %w", out.Result, err)
	}
	return id, nil
}

// Stop is the explicit teardown path. Sends SIGTERM, waits up to 5 seconds
// for clean exit, then sends SIGKILL if needed. Idempotent — calling Stop
// twice (or alongside t.Cleanup's automatic call) is a no-op the second
// time.
func (a *Anvil) Stop() error {
	a.stopOnce.Do(func() {
		if a.Cmd == nil || a.Cmd.Process == nil {
			return
		}
		// Signal the whole process group so any anvil-spawned children die too.
		pgid, err := syscall.Getpgid(a.Cmd.Process.Pid)
		if err == nil {
			_ = syscall.Kill(-pgid, syscall.SIGTERM)
		} else {
			_ = a.Cmd.Process.Signal(syscall.SIGTERM)
		}

		select {
		case werr := <-a.waitCh:
			if werr != nil && !isExpectedExitErr(werr) {
				a.stopErr = werr
			}
		case <-time.After(5 * time.Second):
			if pgid > 0 {
				_ = syscall.Kill(-pgid, syscall.SIGKILL)
			} else {
				_ = a.Cmd.Process.Kill()
			}
			<-a.waitCh
		}
	})
	return a.stopErr
}

// Client constructs an eth.Client populated from this Anvil instance.
// The returned client is read-only; pair it with a Signer (see
// FounderSigner) for write operations.
//
// Returns an error if the underlying RPC is unreachable or the chain
// reports an unexpected chain ID.
func (a *Anvil) Client(ctx context.Context) (*eth.Client, error) {
	return eth.NewClient(ctx, a.URL, big.NewInt(a.ChainID), a.Contracts)
}

// FounderSigner builds an eth.Signer for the Founder account (Anvil
// dev account #0). Use this for transactions that need to come from
// the deployer / network-leader Safe.
func (a *Anvil) FounderSigner() (*eth.Signer, error) {
	return eth.NewSigner(a.Accounts.Founder.PrivateKeyHex, big.NewInt(a.ChainID))
}

// SignerFor builds an eth.Signer for an arbitrary account in this
// Anvil instance. Workers, publishers, and ad-hoc accounts from
// AllAccounts all use the same factory.
func (a *Anvil) SignerFor(acc Account) (*eth.Signer, error) {
	return eth.NewSigner(acc.PrivateKeyHex, big.NewInt(a.ChainID))
}

// pickFreePort asks the kernel for an ephemeral TCP port, then immediately
// releases it. There is a tiny race window between the close and anvil's
// bind, but in practice it is reliable enough for test fixtures.
func pickFreePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// isExpectedExitErr returns true for the exit signals we send ourselves
// during Stop; we don't want to surface those as Stop errors.
func isExpectedExitErr(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
		if status.Signaled() {
			sig := status.Signal()
			return sig == syscall.SIGTERM || sig == syscall.SIGKILL || sig == syscall.SIGINT
		}
	}
	return false
}

// tailString returns the last n bytes of s, or all of s if shorter.
func tailString(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// guard against importing os.Getenv being optimized out in some envs.
var _ = os.Getenv
