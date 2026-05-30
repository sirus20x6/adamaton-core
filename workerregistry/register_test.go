package workerregistry

import (
	"testing"
	"time"
)

// TestHeartbeatJitterWithinPeriod pins the contract heartbeatLoop relies on:
// the one-time startup delay is always in [0, period). If it ever returned
// >= period, a worker would skip its first heartbeat window; if it returned
// negative, the timer would fire immediately and defeat the spread.
func TestHeartbeatJitterWithinPeriod(t *testing.T) {
	const period = 30 * time.Second
	for i := 0; i < 1000; i++ {
		j := heartbeatJitter(period)
		if j < 0 || j >= period {
			t.Fatalf("jitter %v out of [0, %v)", j, period)
		}
	}
}

// TestHeartbeatJitterZeroPeriod guards the degenerate path: a non-positive
// period must not panic (rand.Int63n(0) panics) and must return 0 so boot
// is never blocked.
func TestHeartbeatJitterZeroPeriod(t *testing.T) {
	if got := heartbeatJitter(0); got != 0 {
		t.Errorf("heartbeatJitter(0)=%v want 0", got)
	}
	if got := heartbeatJitter(-time.Second); got != 0 {
		t.Errorf("heartbeatJitter(negative)=%v want 0", got)
	}
}

// TestHeartbeatJitterDecorrelates asserts the jitter actually spreads phase
// rather than clustering. With 2000 draws over a 30s period bucketed into
// thirds, a lockstep (constant) implementation would dump everything into one
// bucket; full jitter should populate all three. This is the property that
// keeps a fleet from landing every heartbeat in the same instant.
func TestHeartbeatJitterDecorrelates(t *testing.T) {
	const period = 30 * time.Second
	const draws = 2000
	var buckets [3]int
	third := int64(period) / 3
	for i := 0; i < draws; i++ {
		j := int64(heartbeatJitter(period))
		idx := j / third
		if idx > 2 {
			idx = 2
		}
		buckets[idx]++
	}
	for i, n := range buckets {
		if n == 0 {
			t.Errorf("bucket %d empty — jitter is not spreading phase across the period", i)
		}
	}
}
