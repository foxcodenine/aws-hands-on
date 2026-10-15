// Package cache keeps temporary copies of product data to reduce DynamoDB reads.
package cache

import (
	"context"
	"time"
)

// Cache lists the methods a cache must have.
// MemoryCache (unit tests) and ValkeyCache (Lambda) both provide these methods.
// Values are strings, such as a product encoded as JSON.
type Cache interface {
	// Get returns the value for key.
	// found is false when the key is missing or has expired.
	// err is set when reading from the cache fails.
	Get(ctx context.Context, key string) (value string, found bool, err error)

	// Set stores value under key for ttl (time to live).
	// After that time, the value counts as missing.
	Set(ctx context.Context, key, value string, ttl time.Duration) error

	// Delete removes the given keys. Missing keys are ignored.
	// keys ...string accepts zero or more keys.
	Delete(ctx context.Context, keys ...string) error
}
