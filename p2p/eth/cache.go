package eth

import (
	"strings"
	"sync"
	"time"
)

// Cache is a concurrency-safe in-memory key/value store with per-entry TTLs.
// It is intentionally minimal: there is no background sweeper goroutine —
// expired entries are evicted lazily on access (or explicitly via Invalidate /
// InvalidatePrefix / Clear). The ledger/federation adapters use this to
// memoize read-side RPC calls that the on-chain event subscriber (events.go)
// invalidates when relevant chain events fire.
//
// The cache stores values as `any`; callers are expected to type-assert.
// Document the key+type contract at the call site.
//
// Concurrency: all public methods are safe for concurrent use. Reads take an
// RLock; writes (Set, Invalidate, InvalidatePrefix, Clear) take a write lock.
//
// Cost notes: InvalidatePrefix iterates every key, so its cost is O(N).
// That's fine for v1.0 where N stays small (a few hundred entries at most).
type Cache struct {
	mu         sync.RWMutex
	entries    map[string]cacheEntry
	defaultTTL time.Duration
}

type cacheEntry struct {
	value  any
	expiry time.Time
}

// NewCache constructs a Cache with the given default TTL. Set uses this TTL;
// callers can override per key via SetWithTTL. A non-positive defaultTTL is
// treated as "never expire" (entries live until manually invalidated).
func NewCache(defaultTTL time.Duration) *Cache {
	return &Cache{
		entries:    make(map[string]cacheEntry),
		defaultTTL: defaultTTL,
	}
}

// Get returns the cached value for key. The second return value is false on a
// miss OR on an expired entry; in the expired case the stale entry is left
// in the map until the next write — Get is RLock-only and intentionally
// avoids the cost of upgrading to a write lock for a lazy sweep.
func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	e, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if !e.expiry.IsZero() && time.Now().After(e.expiry) {
		return nil, false
	}
	return e.value, true
}

// Set stores value under key with the cache's default TTL. A zero or negative
// default TTL means the entry never expires (until Invalidate / Clear).
func (c *Cache) Set(key string, value any) {
	c.SetWithTTL(key, value, c.defaultTTL)
}

// SetWithTTL stores value under key with an explicit TTL. ttl <= 0 means
// "never expire".
func (c *Cache) SetWithTTL(key string, value any, ttl time.Duration) {
	var expiry time.Time
	if ttl > 0 {
		expiry = time.Now().Add(ttl)
	}
	c.mu.Lock()
	c.entries[key] = cacheEntry{value: value, expiry: expiry}
	c.mu.Unlock()
}

// Invalidate removes a single key. No-op if the key was absent.
func (c *Cache) Invalidate(key string) {
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
}

// InvalidatePrefix removes every key beginning with prefix. The implementation
// iterates the whole entry map, so cost is O(N). v1.0 keeps the cache small
// enough that this is acceptable; revisit if entry count balloons.
func (c *Cache) InvalidatePrefix(prefix string) {
	c.mu.Lock()
	for k := range c.entries {
		if strings.HasPrefix(k, prefix) {
			delete(c.entries, k)
		}
	}
	c.mu.Unlock()
}

// Len returns the number of entries currently present in the cache, including
// any that have logically expired but have not yet been swept. Tests should
// treat this as the "physical" count; for "logical" count, drain via Get.
func (c *Cache) Len() int {
	c.mu.RLock()
	n := len(c.entries)
	c.mu.RUnlock()
	return n
}

// Clear removes all entries.
func (c *Cache) Clear() {
	c.mu.Lock()
	c.entries = make(map[string]cacheEntry)
	c.mu.Unlock()
}
