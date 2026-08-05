package eventindexer

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
)

// DefaultBackfillChunkSize stays comfortably below public Sepolia RPC
// providers' eth_getLogs range caps and timeout thresholds.
const DefaultBackfillChunkSize uint64 = 5_000

const minBackfillChunkSize uint64 = 250

var (
	backfillRetryInitialDelay = 2 * time.Second
	backfillRetryMaxDelay     = 2 * time.Minute
)

type blockNumberer interface {
	BlockNumber(context.Context) (uint64, error)
}

// BackfillChunks replays [fromBlock, latest] in bounded FilterOpts ranges.
func BackfillChunks(ctx context.Context, rpc blockNumberer, fromBlock uint64, visit func(*bind.FilterOpts) error) error {
	if rpc == nil {
		return fmt.Errorf("nil rpc handle")
	}
	head, err := blockNumberWithRetry(ctx, rpc)
	if err != nil {
		return fmt.Errorf("eth_blockNumber: %w", err)
	}
	if fromBlock > head {
		return nil
	}
	for start, chunkSize, retryDelay := fromBlock, DefaultBackfillChunkSize, backfillRetryInitialDelay; start <= head; {
		end := start + chunkSize - 1
		if end < start || end > head {
			end = head
		}
		opts := &bind.FilterOpts{Start: start, End: &end, Context: ctx}
		if err := visit(opts); err != nil {
			if chunkSize > minBackfillChunkSize {
				chunkSize /= 2
				if chunkSize < minBackfillChunkSize {
					chunkSize = minBackfillChunkSize
				}
				continue
			}
			if isTransientBackfillError(err) {
				log.Printf("eventindexer: transient backfill error for blocks %d-%d; retrying in %s: %v", start, end, retryDelay, err)
				if err := sleepBackfillRetry(ctx, retryDelay); err != nil {
					return fmt.Errorf("blocks %d-%d: %w", start, end, err)
				}
				retryDelay = nextBackfillRetryDelay(retryDelay)
				continue
			}
			return fmt.Errorf("blocks %d-%d: %w", start, end, err)
		}
		if end == head {
			return nil
		}
		start = end + 1
		retryDelay = backfillRetryInitialDelay
	}
	return nil
}

func blockNumberWithRetry(ctx context.Context, rpc blockNumberer) (uint64, error) {
	delay := backfillRetryInitialDelay
	for {
		head, err := rpc.BlockNumber(ctx)
		if err == nil {
			return head, nil
		}
		if !isTransientBackfillError(err) {
			return 0, err
		}
		log.Printf("eventindexer: transient eth_blockNumber error; retrying in %s: %v", delay, err)
		if err := sleepBackfillRetry(ctx, delay); err != nil {
			return 0, err
		}
		delay = nextBackfillRetryDelay(delay)
	}
}

func sleepBackfillRetry(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func nextBackfillRetryDelay(current time.Duration) time.Duration {
	next := current * 2
	if next < current || next > backfillRetryMaxDelay {
		return backfillRetryMaxDelay
	}
	return next
}

func isTransientBackfillError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}
	text := strings.ToLower(err.Error())
	transientNeedles := []string{
		"429",
		"too many requests",
		"rate limit",
		"timeout",
		"deadline exceeded",
		"connection reset",
		"connection refused",
		"temporary failure",
		"temporarily unavailable",
		"eof",
	}
	for _, needle := range transientNeedles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}
