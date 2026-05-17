package eth

import "errors"

// Sentinel errors for the eth adapter. Wrap with fmt.Errorf("...: %w", err)
// when adding context; consumers match via errors.Is.
var (
	// ErrRPC indicates the JSON-RPC endpoint was unreachable or replied
	// malformed. Distinguishes connectivity faults from chain reverts.
	ErrRPC = errors.New("eth: rpc unreachable or malformed response")

	// ErrChainIDMismatch is returned by NewClient when eth_chainId disagrees
	// with the chainID configured at construction.
	ErrChainIDMismatch = errors.New("eth: chain ID mismatch")

	// ErrRevert wraps a transaction that the EVM reverted. The wrapped error
	// carries the revert reason if the RPC returned one.
	ErrRevert = errors.New("eth: transaction reverted")

	// ErrNonceConflict means re-signing with a refreshed nonce failed too
	// many times (e.g. another in-flight tx keeps overtaking us).
	ErrNonceConflict = errors.New("eth: nonce conflict after retries exhausted")

	// ErrPrecisionLoss is returned by WeiToGw when the wei amount has
	// non-zero sub-gwei digits that would be discarded silently.
	ErrPrecisionLoss = errors.New("eth: wei value has sub-gwei precision; floor would lose value")

	// ErrAmountOverflow is returned by helpers that would overflow Gwei's
	// int64 range (e.g. converting > 9.22 billion ETH).
	ErrAmountOverflow = errors.New("eth: amount exceeds int64 gwei range")

	// ErrNoSigner is returned from write methods that don't have a signer
	// configured (read-only client).
	ErrNoSigner = errors.New("eth: write attempted without signer")

	// ErrTxTimeout is returned when waiting for receipt exceeds the
	// configured deadline.
	ErrTxTimeout = errors.New("eth: tx receipt wait timed out")
)
