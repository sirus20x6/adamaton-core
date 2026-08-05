package eventindexer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
)

type fakeBlockNumberer struct {
	head uint64
	err  error
}

func (f fakeBlockNumberer) BlockNumber(context.Context) (uint64, error) {
	return f.head, f.err
}

func TestBackfillChunks(t *testing.T) {
	t.Run("single chunk", func(t *testing.T) {
		got := collectBackfillChunks(t, 10, 20)
		want := [][2]uint64{{10, 20}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ranges = %v, want %v", got, want)
		}
	})

	t.Run("multiple chunks", func(t *testing.T) {
		got := collectBackfillChunks(t, 1, DefaultBackfillChunkSize+3)
		want := [][2]uint64{
			{1, DefaultBackfillChunkSize},
			{DefaultBackfillChunkSize + 1, DefaultBackfillChunkSize + 3},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ranges = %v, want %v", got, want)
		}
	})

	t.Run("from after head", func(t *testing.T) {
		got := collectBackfillChunks(t, 21, 20)
		if len(got) != 0 {
			t.Fatalf("ranges = %v, want none", got)
		}
	})

	t.Run("rpc error", func(t *testing.T) {
		errBoom := errors.New("boom")
		err := BackfillChunks(context.Background(), fakeBlockNumberer{err: errBoom}, 1, func(*bind.FilterOpts) error {
			t.Fatal("visit should not be called")
			return nil
		})
		if !errors.Is(err, errBoom) {
			t.Fatalf("error = %v, want wrapping %v", err, errBoom)
		}
	})

	t.Run("visit error includes range", func(t *testing.T) {
		errBoom := errors.New("boom")
		err := BackfillChunks(context.Background(), fakeBlockNumberer{head: 20}, 10, func(*bind.FilterOpts) error {
			return errBoom
		})
		if !errors.Is(err, errBoom) {
			t.Fatalf("error = %v, want wrapping %v", err, errBoom)
		}
		if got, want := err.Error(), "blocks 10-20"; !strings.Contains(got, want) {
			t.Fatalf("error = %q, want substring %q", got, want)
		}
	})

	t.Run("shrinks chunk on visit error", func(t *testing.T) {
		errBoom := errors.New("boom")
		var got [][2]uint64
		err := BackfillChunks(context.Background(), fakeBlockNumberer{head: DefaultBackfillChunkSize + 10}, 1, func(opts *bind.FilterOpts) error {
			if opts.End == nil {
				return fmt.Errorf("End is nil")
			}
			got = append(got, [2]uint64{opts.Start, *opts.End})
			if opts.Start == 1 && *opts.End == DefaultBackfillChunkSize {
				return errBoom
			}
			return nil
		})
		if err != nil {
			t.Fatalf("BackfillChunks: %v", err)
		}
		want := [][2]uint64{
			{1, DefaultBackfillChunkSize},
			{1, DefaultBackfillChunkSize / 2},
			{DefaultBackfillChunkSize/2 + 1, DefaultBackfillChunkSize},
			{DefaultBackfillChunkSize + 1, DefaultBackfillChunkSize + 10},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ranges = %v, want %v", got, want)
		}
	})

	t.Run("retries transient visit error at minimum chunk", func(t *testing.T) {
		withBackfillRetryDelay(t, time.Millisecond)
		var calls int
		err := BackfillChunks(context.Background(), fakeBlockNumberer{head: 20}, 10, func(*bind.FilterOpts) error {
			calls++
			if calls < 7 {
				return errors.New("429 Too Many Requests: rate limit exceeded")
			}
			return nil
		})
		if err != nil {
			t.Fatalf("BackfillChunks: %v", err)
		}
		if calls != 7 {
			t.Fatalf("calls = %d, want 7", calls)
		}
	})

	t.Run("writes checkpoint after successful chunks", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "audit.checkpoint")
		ctx := WithBackfillCheckpoint(context.Background(), path)
		err := BackfillChunks(ctx, fakeBlockNumberer{head: DefaultBackfillChunkSize + 3}, 1, func(*bind.FilterOpts) error {
			return nil
		})
		if err != nil {
			t.Fatalf("BackfillChunks: %v", err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read checkpoint: %v", err)
		}
		want := fmt.Sprintf("%d\n", DefaultBackfillChunkSize+4)
		if string(got) != want {
			t.Fatalf("checkpoint = %q, want %q", string(got), want)
		}
	})
}

func TestResolveBackfillStart(t *testing.T) {
	t.Run("uses checkpoint when newer", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "monitor.checkpoint")
		if err := WriteCheckpoint(path, 25); err != nil {
			t.Fatalf("WriteCheckpoint: %v", err)
		}
		got, err := ResolveBackfillStart(context.Background(), fakeBlockNumberer{head: 100}, 10, path, 0)
		if err != nil {
			t.Fatalf("ResolveBackfillStart: %v", err)
		}
		if got != 25 {
			t.Fatalf("start = %d, want 25", got)
		}
	})

	t.Run("configured floor wins over older checkpoint", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "monitor.checkpoint")
		if err := WriteCheckpoint(path, 10); err != nil {
			t.Fatalf("WriteCheckpoint: %v", err)
		}
		got, err := ResolveBackfillStart(context.Background(), fakeBlockNumberer{head: 100}, 25, path, 0)
		if err != nil {
			t.Fatalf("ResolveBackfillStart: %v", err)
		}
		if got != 25 {
			t.Fatalf("start = %d, want 25", got)
		}
	})

	t.Run("max backfill blocks caps stale start", func(t *testing.T) {
		got, err := ResolveBackfillStart(context.Background(), fakeBlockNumberer{head: 100}, 1, "", 10)
		if err != nil {
			t.Fatalf("ResolveBackfillStart: %v", err)
		}
		if got != 91 {
			t.Fatalf("start = %d, want 91", got)
		}
	})
}

func TestLatestWatchStart(t *testing.T) {
	got, err := LatestWatchStart(context.Background(), fakeBlockNumberer{head: 100})
	if err != nil {
		t.Fatalf("LatestWatchStart: %v", err)
	}
	if got != 100 {
		t.Fatalf("start = %d, want 100", got)
	}
}

func collectBackfillChunks(t *testing.T, from, head uint64) [][2]uint64 {
	t.Helper()
	var got [][2]uint64
	err := BackfillChunks(context.Background(), fakeBlockNumberer{head: head}, from, func(opts *bind.FilterOpts) error {
		if opts.End == nil {
			return fmt.Errorf("End is nil")
		}
		got = append(got, [2]uint64{opts.Start, *opts.End})
		return nil
	})
	if err != nil {
		t.Fatalf("BackfillChunks: %v", err)
	}
	return got
}

func withBackfillRetryDelay(t *testing.T, d time.Duration) {
	t.Helper()
	oldInitial := backfillRetryInitialDelay
	oldMax := backfillRetryMaxDelay
	backfillRetryInitialDelay = d
	backfillRetryMaxDelay = d
	t.Cleanup(func() {
		backfillRetryInitialDelay = oldInitial
		backfillRetryMaxDelay = oldMax
	})
}
