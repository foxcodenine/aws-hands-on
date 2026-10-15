package cache

import (
	"context"
	"time"
)

// Check at build time that *MemoryCache has all methods required by Cache.
// The build fails if a method is missing.
var _ Cache = (*MemoryCache)(nil)

// ---------------------------------------------------------------------

// entry holds a cached value and the time it expires.
type entry struct {
	value     string
	expiresAt time.Time
}

// ---------------------------------------------------------------------

// MemoryCache stores cached values in a Go map for unit tests.
// Expired values count as missing.
// Its methods return nil for the error result required by Cache.
type MemoryCache struct {
	entries map[string]entry
}

// ---------------------------------------------------------------------

// NewMemoryCache creates an empty cache ready to use in unit tests.
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{entries: map[string]entry{}}
}

// ---------------------------------------------------------------------

// Get returns the cached value for key.
// found is false when the key is missing or its value has expired.
func (c *MemoryCache) Get(ctx context.Context, key string) (string, bool, error) {

	// Step 1: look up the key. Return found = false if it is missing.
	cachedEntry, ok := c.entries[key]

	if !ok {
		return "", false, nil
	}

	// Step 2: remove an expired value and return found = false.
	if time.Now().After(cachedEntry.expiresAt) {
		delete(c.entries, key)

		return "", false, nil
	}

	// Step 3: return the value with found = true.
	return cachedEntry.value, true, nil
}

// ---------------------------------------------------------------------

// Set stores value under key for ttl (time to live).
func (c *MemoryCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {

	// Store the value with an expiry time of now plus ttl.
	c.entries[key] = entry{value: value, expiresAt: time.Now().Add(ttl)}

	return nil
}

// ---------------------------------------------------------------------

// Delete removes the given keys from the cache. Missing keys are ignored.
func (c *MemoryCache) Delete(ctx context.Context, keys ...string) error {

	// Remove each key from the map.
	for _, key := range keys {
		delete(c.entries, key)
	}

	return nil
}
