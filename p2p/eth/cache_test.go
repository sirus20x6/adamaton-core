package eth

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestCacheSetGet(t *testing.T) {
	c := NewCache(time.Minute)
	c.Set("k", 42)
	v, ok := c.Get("k")
	if !ok {
		t.Fatal("Get(k): miss after Set")
	}
	if got, _ := v.(int); got != 42 {
		t.Fatalf("Get(k) = %v; want 42", v)
	}
}

func TestCacheGetMiss(t *testing.T) {
	c := NewCache(time.Minute)
	v, ok := c.Get("nope")
	if ok || v != nil {
		t.Fatalf("Get(nope) = (%v, %v); want (nil, false)", v, ok)
	}
}

func TestCacheTTLExpiry(t *testing.T) {
	c := NewCache(50 * time.Millisecond)
	c.Set("k", "v")
	if _, ok := c.Get("k"); !ok {
		t.Fatal("Get right after Set should hit")
	}
	time.Sleep(80 * time.Millisecond)
	if _, ok := c.Get("k"); ok {
		t.Fatal("Get after TTL elapsed should miss")
	}
}

func TestCacheSetWithTTL(t *testing.T) {
	// Default TTL is long; per-key TTL is short. Verifies SetWithTTL overrides
	// the default.
	c := NewCache(time.Hour)
	c.SetWithTTL("ephemeral", "v", 40*time.Millisecond)
	if _, ok := c.Get("ephemeral"); !ok {
		t.Fatal("Get right after SetWithTTL should hit")
	}
	time.Sleep(80 * time.Millisecond)
	if _, ok := c.Get("ephemeral"); ok {
		t.Fatal("Get after per-key TTL elapsed should miss")
	}
}

func TestCacheZeroTTLNeverExpires(t *testing.T) {
	// Zero or negative TTL means "never expire". Verify by sleeping a tick.
	c := NewCache(0)
	c.Set("forever", "yes")
	time.Sleep(20 * time.Millisecond)
	if _, ok := c.Get("forever"); !ok {
		t.Fatal("zero-TTL entry should not have expired")
	}
}

func TestCacheInvalidate(t *testing.T) {
	c := NewCache(time.Minute)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Invalidate("a")
	if _, ok := c.Get("a"); ok {
		t.Fatal("Get(a) after Invalidate should miss")
	}
	if _, ok := c.Get("b"); !ok {
		t.Fatal("Get(b) after Invalidate(a) should still hit")
	}
}

func TestCacheInvalidatePrefix(t *testing.T) {
	c := NewCache(time.Minute)
	c.Set("ledger:stake:0xa", 1)
	c.Set("ledger:stake:0xb", 2)
	c.Set("ledger:reserve", 3)
	c.Set("fed:rep:0xa", 4)

	c.InvalidatePrefix("ledger:stake:")
	if _, ok := c.Get("ledger:stake:0xa"); ok {
		t.Fatal("ledger:stake:0xa should be gone")
	}
	if _, ok := c.Get("ledger:stake:0xb"); ok {
		t.Fatal("ledger:stake:0xb should be gone")
	}
	if _, ok := c.Get("ledger:reserve"); !ok {
		t.Fatal("ledger:reserve should survive (different prefix)")
	}
	if _, ok := c.Get("fed:rep:0xa"); !ok {
		t.Fatal("fed:rep:0xa should survive (different prefix)")
	}
}

func TestCacheLen(t *testing.T) {
	c := NewCache(time.Minute)
	if got := c.Len(); got != 0 {
		t.Fatalf("Len() = %d; want 0", got)
	}
	c.Set("a", 1)
	c.Set("b", 2)
	if got := c.Len(); got != 2 {
		t.Fatalf("Len() = %d; want 2", got)
	}
	c.Invalidate("a")
	if got := c.Len(); got != 1 {
		t.Fatalf("Len() after Invalidate = %d; want 1", got)
	}
}

func TestCacheClear(t *testing.T) {
	c := NewCache(time.Minute)
	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3)
	c.Clear()
	if got := c.Len(); got != 0 {
		t.Fatalf("Len() after Clear = %d; want 0", got)
	}
	if _, ok := c.Get("a"); ok {
		t.Fatal("Get after Clear should miss")
	}
}

// TestCacheConcurrent hammers the cache with 100 goroutines doing concurrent
// Set/Get/Invalidate. Combined with `go test -race`, this proves the mutex
// discipline is correct. The test does not assert specific final state — it
// only requires the run to complete without races or panics.
func TestCacheConcurrent(t *testing.T) {
	c := NewCache(time.Second)
	const goroutines = 100
	const ops = 200

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < ops; i++ {
				key := fmt.Sprintf("k:%d:%d", id%5, i%10)
				switch i % 4 {
				case 0:
					c.Set(key, i)
				case 1:
					c.Get(key)
				case 2:
					c.Invalidate(key)
				case 3:
					c.InvalidatePrefix(fmt.Sprintf("k:%d:", id%5))
				}
			}
		}(g)
	}
	wg.Wait()
}
