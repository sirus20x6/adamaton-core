package eth

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Signer wraps a private key and serializes nonce management for the
// account. All transactions for one account flow through one Signer; this is
// the only way to keep nonces monotone in the face of concurrent writes.
//
// The signer does NOT submit transactions itself. Adapters call
// TransactOpts(ctx) to build a *bind.TransactOpts they pass to abigen's
// generated write methods. The opts carry a NoSend=false signer that uses
// the cached private key.
//
// Retry-on-revert: callers use SendWithRetry to wrap a function that returns
// a *types.Transaction; on a nonce-too-low or replacement-underpriced revert
// the signer drops its cached nonce, refetches via PendingNonceAt, and
// re-invokes the function. Bounded to maxRetries attempts.
type Signer struct {
	key   *ecdsa.PrivateKey
	from  common.Address
	chain *big.Int

	mu        sync.Mutex
	nonce     uint64
	nonceHave bool
	gasLimit  uint64
}

const (
	defaultGasLimit = uint64(500_000)
	maxRetries      = 3
)

// NewSigner builds a Signer from a hex-encoded private key (with or without
// the 0x prefix). chainID is required to construct EIP-155-signed
// transactions.
func NewSigner(privKeyHex string, chainID *big.Int) (*Signer, error) {
	hex := strings.TrimPrefix(privKeyHex, "0x")
	key, err := crypto.HexToECDSA(hex)
	if err != nil {
		return nil, fmt.Errorf("eth: parse private key: %w", err)
	}
	if chainID == nil {
		return nil, errors.New("eth: chainID required")
	}
	return &Signer{
		key:      key,
		from:     crypto.PubkeyToAddress(key.PublicKey),
		chain:    new(big.Int).Set(chainID),
		gasLimit: defaultGasLimit,
	}, nil
}

// NewSignerFromEnv loads the private key from the named env var. Convenient
// for production where keys come from a vault-injected env.
func NewSignerFromEnv(envName string, chainID *big.Int) (*Signer, error) {
	raw := os.Getenv(envName)
	if raw == "" {
		return nil, fmt.Errorf("eth: env var %s not set", envName)
	}
	return NewSigner(raw, chainID)
}

// Address returns the on-chain address derived from the private key.
func (s *Signer) Address() common.Address { return s.from }

// SetGasLimit overrides the per-tx gas limit. Defaults to 500k.
func (s *Signer) SetGasLimit(g uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gasLimit = g
}

// nonceProvider lets us mock PendingNonceAt in tests. The Client always
// satisfies it; the test harness supplies a fake.
type nonceProvider interface {
	PendingNonceAt(ctx context.Context, account common.Address) (uint64, error)
}

// reserveNonce returns the next nonce to use for a tx. If a cached nonce is
// available, it's used and incremented atomically; otherwise the chain is
// queried.
func (s *Signer) reserveNonce(ctx context.Context, np nonceProvider) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.nonceHave {
		n, err := np.PendingNonceAt(ctx, s.from)
		if err != nil {
			return 0, fmt.Errorf("%w: pending nonce: %v", ErrRPC, err)
		}
		s.nonce = n
		s.nonceHave = true
	}
	used := s.nonce
	s.nonce++
	return used, nil
}

// invalidateNonce drops the cached value so the next reserveNonce refetches
// from the chain. Called on submission failures where we no longer know what
// the true nonce should be (revert, replacement-underpriced, etc).
func (s *Signer) invalidateNonce() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nonceHave = false
}

// TransactOpts builds a *bind.TransactOpts pre-filled with the signer's
// nonce, gas limit, and EIP-155 signer. The returned opts has NoSend=false,
// so passing it to an abigen-generated write method submits the tx.
//
// Caller should arrange ctx with a deadline; the abigen-generated methods
// honor it for the underlying RPC call.
func (s *Signer) TransactOpts(ctx context.Context, np nonceProvider) (*bind.TransactOpts, error) {
	nonce, err := s.reserveNonce(ctx, np)
	if err != nil {
		return nil, err
	}
	opts, err := bind.NewKeyedTransactorWithChainID(s.key, s.chain)
	if err != nil {
		return nil, fmt.Errorf("eth: keyed transactor: %w", err)
	}
	opts.Context = ctx
	opts.Nonce = new(big.Int).SetUint64(nonce)
	opts.GasLimit = s.gasLimit
	return opts, nil
}

// WaitMined blocks until tx is mined or ctx is cancelled. Wraps go-ethereum's
// bind.WaitMined and translates timeout / status into our sentinel errors.
//
// On a successful receipt with Status != 1 (post-Byzantium revert), returns
// ErrRevert. On context cancellation, returns ErrTxTimeout.
//
// txProvider is an interface satisfied by Client; tests can pass a fake.
func (s *Signer) WaitMined(ctx context.Context, tp interface {
	TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error)
}, tx *types.Transaction) (*types.Receipt, error) {
	deadline, _ := ctx.Deadline()
	if deadline.IsZero() {
		c, cancel := context.WithTimeout(ctx, defaultTxTimeout)
		defer cancel()
		ctx = c
	}
	// Poll every 500ms — Anvil blocks instantly but real testnets are ~2s.
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		receipt, err := tp.TransactionReceipt(ctx, tx.Hash())
		if err == nil && receipt != nil {
			if receipt.Status != types.ReceiptStatusSuccessful {
				return receipt, fmt.Errorf("%w: tx %s status=%d", ErrRevert, tx.Hash().Hex(), receipt.Status)
			}
			return receipt, nil
		}
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return nil, ErrTxTimeout
			}
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

// isRetryableRevert decides whether an error from a submit attempt is the
// kind of nonce confusion that warrants a refetch+retry.
func isRetryableRevert(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "nonce too low"):
		return true
	case strings.Contains(msg, "replacement transaction underpriced"):
		return true
	case strings.Contains(msg, "already known"):
		return true
	}
	return false
}
