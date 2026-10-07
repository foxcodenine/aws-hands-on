// Package cache keeps short-lived copies of things that are read often, so
// most reads never have to reach DynamoDB.
package cache

import (
	"context"
	"time"
)

// Cache is what the cached repository needs from a cache. Two kinds will fit
// it: an in-memory one for the unit tests, and a Valkey one for the Lambdas -
// the same trick as ProductStore, which lets the tests use the in-memory
// catalog instead of DynamoDB.
//
// Values are strings: a product is stored as its JSON text.
type Cache interface {
	// Get looks a key up. found is false on a miss: the key isn't there, or
	// its time ran out. err is only for "the cache itself failed".
	Get(ctx context.Context, key string) (value string, found bool, err error)

	// Set stores a value for ttl ("time to live"). After that, the cache
	// forgets it by itself, so a copy can never stay out of date for longer.
	Set(ctx context.Context, key, value string, ttl time.Duration) error

	// Delete removes one or more keys, so the next read fetches the fresh
	// version. keys ...string means "any number of keys".
	Delete(ctx context.Context, keys ...string) error
}
