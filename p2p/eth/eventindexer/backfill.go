package eventindexer

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
)

// DefaultBackfillChunkSize stays below public Sepolia RPC providers' common
// 50k-block eth_getLogs limit.
const DefaultBackfillChunkSize uint64 = 49_000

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
	for start := fromBlock; start <= head; {
		end := start + DefaultBackfillChunkSize - 1
		if end < start || end > head {
			end = head
		}
		opts := &bind.FilterOpts{Start: start, End: &end, Context: ctx}
		if err := visit(opts); err != nil {
			return fmt.Errorf("blocks %d-%d: %w", start, end, err)
		}
		if end == head {
			return nil
		}
		start = end + 1
	}
	return nil
}
