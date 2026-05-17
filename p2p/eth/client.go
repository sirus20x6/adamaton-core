package eth

import (
	"context"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"

	"github.com/sirus20x6/adamaton-core/p2p/eth/abigen"
)

// ContractAddresses holds the deployed addresses of the four v1.0 contracts.
// Zero-valued addresses mean "not deployed yet" — callers that hit a method
// requiring an unset address will get an explicit error from the bound
// contract layer rather than a silent nil-deref.
type ContractAddresses struct {
	Registry   common.Address
	Ledger     common.Address
	Federation common.Address
	Audit      common.Address
}

// Client wraps an ethclient.Client plus the four contract bindings the
// adapter cares about. It is concurrency-safe; the underlying ethclient is
// itself goroutine-safe.
type Client struct {
	rpc     *ethclient.Client
	chainID *big.Int
	addr    ContractAddresses

	// Bindings are constructed lazily on first access so a zero-addressed
	// contract doesn't error at NewClient time.
	bindMu sync.Mutex
	regB   *abigen.Registry
	ledB   *abigen.Ledger
	fedB   *abigen.Federation
	audB   *abigen.Audit
}

// NewClient dials rpcURL and verifies that the chain reports the expected
// chainID. Returns ErrRPC on dial/IO failures and ErrChainIDMismatch when
// chains disagree.
//
// chainID may be nil to skip the check (useful in local Anvil where the chain
// ID is whatever the user passed to `anvil --chain-id`).
func NewClient(ctx context.Context, rpcURL string, chainID *big.Int, addrs ContractAddresses) (*Client, error) {
	rpc, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return nil, fmt.Errorf("%w: dial %s: %v", ErrRPC, rpcURL, err)
	}
	if chainID != nil {
		actual, err := rpc.ChainID(ctx)
		if err != nil {
			rpc.Close()
			return nil, fmt.Errorf("%w: eth_chainId: %v", ErrRPC, err)
		}
		if actual.Cmp(chainID) != 0 {
			rpc.Close()
			return nil, fmt.Errorf("%w: configured %s, chain reported %s", ErrChainIDMismatch, chainID, actual)
		}
	} else {
		// Even with no expected chainID, fetch it once so the cached value
		// is available; failure here is informational, not fatal.
		got, err := rpc.ChainID(ctx)
		if err == nil {
			chainID = got
		}
	}
	return &Client{rpc: rpc, chainID: chainID, addr: addrs}, nil
}

// Close releases the underlying RPC connection. Subsequent operations on
// this Client return ErrRPC.
func (c *Client) Close() {
	if c.rpc != nil {
		c.rpc.Close()
	}
}

// RPC returns the underlying ethclient. Used by events.go and the signer for
// chain-state queries. Don't call write methods on the returned handle —
// route those through the Signer.
func (c *Client) RPC() *ethclient.Client { return c.rpc }

// ChainID returns the cached chain ID (may be nil if NewClient was given nil
// and the chain didn't reply to the eagerly-attempted query).
func (c *Client) ChainID() *big.Int {
	if c.chainID == nil {
		return nil
	}
	return new(big.Int).Set(c.chainID)
}

// Addresses returns the configured contract addresses.
func (c *Client) Addresses() ContractAddresses { return c.addr }

// Registry returns the bound Registry contract handle, creating it on first
// access. The Address field of the configured Registry is used; zero
// addresses produce a handle that will revert on every call.
func (c *Client) Registry() (*abigen.Registry, error) {
	c.bindMu.Lock()
	defer c.bindMu.Unlock()
	if c.regB != nil {
		return c.regB, nil
	}
	b, err := abigen.NewRegistry(c.addr.Registry, c.rpc)
	if err != nil {
		return nil, fmt.Errorf("%w: bind Registry: %v", ErrRPC, err)
	}
	c.regB = b
	return b, nil
}

// Ledger returns the bound Ledger contract handle.
func (c *Client) Ledger() (*abigen.Ledger, error) {
	c.bindMu.Lock()
	defer c.bindMu.Unlock()
	if c.ledB != nil {
		return c.ledB, nil
	}
	b, err := abigen.NewLedger(c.addr.Ledger, c.rpc)
	if err != nil {
		return nil, fmt.Errorf("%w: bind Ledger: %v", ErrRPC, err)
	}
	c.ledB = b
	return b, nil
}

// Federation returns the bound Federation contract handle.
func (c *Client) Federation() (*abigen.Federation, error) {
	c.bindMu.Lock()
	defer c.bindMu.Unlock()
	if c.fedB != nil {
		return c.fedB, nil
	}
	b, err := abigen.NewFederation(c.addr.Federation, c.rpc)
	if err != nil {
		return nil, fmt.Errorf("%w: bind Federation: %v", ErrRPC, err)
	}
	c.fedB = b
	return b, nil
}

// Audit returns the bound Audit contract handle.
func (c *Client) Audit() (*abigen.Audit, error) {
	c.bindMu.Lock()
	defer c.bindMu.Unlock()
	if c.audB != nil {
		return c.audB, nil
	}
	b, err := abigen.NewAudit(c.addr.Audit, c.rpc)
	if err != nil {
		return nil, fmt.Errorf("%w: bind Audit: %v", ErrRPC, err)
	}
	c.audB = b
	return b, nil
}

// defaultTxTimeout governs how long write-side helpers will wait for a
// transaction receipt before returning ErrTxTimeout.
const defaultTxTimeout = 60 * time.Second
