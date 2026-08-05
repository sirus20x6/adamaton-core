package eventindexer

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
)

// DefaultBackfillChunkSize stays comfortably below public Sepolia RPC
// providers' eth_getLogs range caps and timeout thresholds.
const DefaultBackfillChunkSize uint64 = 5_000

const minBackfillChunkSize uint64 = 250

type blockNumberer interface {
	BlockNumber(context.Context) (uint64, error)
}

// BackfillChunks replays [fromBlock, latest] in bounded FilterOpts ranges.
func BackfillChunks(ctx context.Context, rpc blockNumberer, fromBlock uint64, visit func(*bind.FilterOpts) error) error {
	if rpc == nil {
		return fmt.Errorf("nil rpc handle")
	}
	head, err := rpc.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("eth_blockNumber: %w", err)
	}
	if fromBlock > head {
		return nil
	}
	for start, chunkSize := fromBlock, DefaultBackfillChunkSize; start <= head; {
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
			return fmt.Errorf("blocks %d-%d: %w", start, end, err)
		}
		if end == head {
			return nil
		}
		start = end + 1
	}
	return nil
}
