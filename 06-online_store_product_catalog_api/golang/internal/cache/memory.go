package cache

import (
	"context"
	"time"
)

// This line only checks, when the code compiles, that *MemoryCache has every
// method Cache needs. If one were missing, go build would fail right here.
var _ Cache = (*MemoryCache)(nil)

// ---------------------------------------------------------------------

// entry is one stored value, and the moment it stops counting.
type entry struct {
	value     string
	expiresAt time.Time
}

// ---------------------------------------------------------------------

// MemoryCache is a cache in a plain Go map, for the unit tests - the cache's
// counterpart of MemoryProductRepository. It behaves like a real cache: an
// expired value is a miss. Its methods never fail; they return an error only
// to fit the Cache interface.
type MemoryCache struct {
	entries map[string]entry
}

// ---------------------------------------------------------------------

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{entries: map[string]entry{}}
}

// ---------------------------------------------------------------------

// Get returns the value for key, or found = false when it isn't there or its
// time ran out.
func (c *MemoryCache) Get(ctx context.Context, key string) (string, bool, error) {
	e, ok := c.entries[key]

	if !ok {
		return "", false, nil
	}

	// An expired value counts as a miss, the same as in a real cache.
	if time.Now().After(e.expiresAt) {
		delete(c.entries, key)

		return "", false, nil
	}

	return e.value, true, nil
}

// ---------------------------------------------------------------------

// Set stores value under key, until ttl has passed.
func (c *MemoryCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	c.entries[key] = entry{value: value, expiresAt: time.Now().Add(ttl)}

	return nil
}

// ---------------------------------------------------------------------

// Delete removes the keys. A key that isn't there is fine.
func (c *MemoryCache) Delete(ctx context.Context, keys ...string) error {
	for _, key := range keys {
		delete(c.entries, key)
	}

	return nil
}
