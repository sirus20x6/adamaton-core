package eventindexer

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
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

type backfillProgressKey struct{}

type backfillProgressFunc func(startBlock, endBlock uint64) error

// WithBackfillCheckpoint returns a context that records the next block to
// replay after each successfully processed chunk.
func WithBackfillCheckpoint(ctx context.Context, path string) context.Context {
	if path == "" {
		return ctx
	}
	return context.WithValue(ctx, backfillProgressKey{}, backfillProgressFunc(func(_, endBlock uint64) error {
		nextBlock := endBlock + 1
		if nextBlock == 0 {
			nextBlock = endBlock
		}
		return WriteCheckpoint(path, nextBlock)
	}))
}

// ResolveBackfillStart combines an operator-configured floor with an optional
// checkpoint and max window. The checkpoint wins over the configured floor
// when it is newer; maxBackfillBlocks caps first-run or stale-checkpoint
// replays to the most recent N blocks.
func ResolveBackfillStart(ctx context.Context, rpc blockNumberer, configuredFromBlock uint64, checkpointFile string, maxBackfillBlocks uint64) (uint64, error) {
	start := configuredFromBlock
	if checkpointFile != "" {
		checkpoint, ok, err := ReadCheckpoint(checkpointFile)
		if err != nil {
			return 0, err
		}
		if ok && checkpoint > start {
			start = checkpoint
		}
	}
	if maxBackfillBlocks > 0 {
		if rpc == nil {
			return 0, fmt.Errorf("nil rpc handle")
		}
		head, err := blockNumberWithRetry(ctx, rpc)
		if err != nil {
			return 0, fmt.Errorf("eth_blockNumber: %w", err)
		}
		floor := head
		if maxBackfillBlocks <= head {
			floor = head - maxBackfillBlocks + 1
		}
		if floor > start {
			start = floor
		}
	}
	return start, nil
}

// LatestWatchStart returns a conservative start block for live Watch*
// subscriptions. A nil WatchOpts.Start can make some RPC providers treat the
// subscription as an unbounded historical log request before switching live;
// starting at the current head avoids provider range caps while allowing
// idempotent duplicate handling for the head block just backfilled.
func LatestWatchStart(ctx context.Context, rpc blockNumberer) (uint64, error) {
	if rpc == nil {
		return 0, fmt.Errorf("nil rpc handle")
	}
	head, err := blockNumberWithRetry(ctx, rpc)
	if err != nil {
		return 0, fmt.Errorf("eth_blockNumber: %w", err)
	}
	return head, nil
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
		if err := recordBackfillProgress(ctx, start, end); err != nil {
			return fmt.Errorf("checkpoint blocks %d-%d: %w", start, end, err)
		}
		if end == head {
			return nil
		}
		start = end + 1
		retryDelay = backfillRetryInitialDelay
	}
	return nil
}

// ReadCheckpoint reads a decimal block number checkpoint. The boolean is false
// when no checkpoint has been created yet.
func ReadCheckpoint(path string) (uint64, bool, error) {
	if path == "" {
		return 0, false, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("read checkpoint %s: %w", path, err)
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return 0, false, nil
	}
	block, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return 0, false, fmt.Errorf("parse checkpoint %s: %w", path, err)
	}
	return block, true, nil
}

// WriteCheckpoint atomically writes the next block number a later restart
// should replay from.
func WriteCheckpoint(path string, nextBlock uint64) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir checkpoint dir %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create checkpoint temp %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	removeTmp := true
	defer func() {
		if removeTmp {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := fmt.Fprintf(tmp, "%d\n", nextBlock); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write checkpoint temp %s: %w", tmpPath, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close checkpoint temp %s: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename checkpoint %s: %w", path, err)
	}
	removeTmp = false
	return nil
}

func recordBackfillProgress(ctx context.Context, startBlock, endBlock uint64) error {
	fn, _ := ctx.Value(backfillProgressKey{}).(backfillProgressFunc)
	if fn == nil {
		return nil
	}
	return fn(startBlock, endBlock)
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
