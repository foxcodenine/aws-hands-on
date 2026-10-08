package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/valkey-io/valkey-go"
)

// This line only checks, when the code compiles, that *ValkeyCache has every
// method Cache needs - the same check as for MemoryCache.
var _ Cache = (*ValkeyCache)(nil)

// ---------------------------------------------------------------------

// ValkeyCache is the real Cache: a Valkey server, a fast store of keys and
// values in memory that every Lambda shares. In AWS it's ElastiCache for
// Valkey; in the CI tests, a Valkey container.
type ValkeyCache struct {
	client valkey.Client
}

// ---------------------------------------------------------------------

// NewValkeyCache connects to the Valkey server at address, e.g.
// "localhost:6379". It's made once, when a Lambda starts, and then shared by
// every request.
func NewValkeyCache(address string) (*ValkeyCache, error) {
	client, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: []string{address},

		// Client-side caching is a valkey-go extra 06 doesn't use. Off, so it
		// works with any Valkey server.
		DisableCache: true,
	})

	if err != nil {
		return nil, fmt.Errorf("connect to valkey at %s: %w", address, err)
	}

	return &ValkeyCache{client: client}, nil
}

// ---------------------------------------------------------------------

// Get sends GET key. Valkey answers "no such key" with a special nil reply,
// which is a miss, not a failure.
func (c *ValkeyCache) Get(ctx context.Context, key string) (string, bool, error) {
	cmd := c.client.B().Get().Key(key).Build()

	value, err := c.client.Do(ctx, cmd).ToString()

	if valkey.IsValkeyNil(err) {
		return "", false, nil
	}

	if err != nil {
		return "", false, fmt.Errorf("valkey GET %s: %w", key, err)
	}

	return value, true, nil
}

// ---------------------------------------------------------------------

// Set sends SET key value EX <seconds>. Valkey keeps the TTL itself: it
// deletes the key on its own when the time is up.
func (c *ValkeyCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	cmd := c.client.B().Set().Key(key).Value(value).Ex(ttl).Build()

	err := c.client.Do(ctx, cmd).Error()

	if err != nil {
		return fmt.Errorf("valkey SET %s: %w", key, err)
	}

	return nil
}

// ---------------------------------------------------------------------

// Delete removes the keys. In AWS the cache is split into parts (a cluster),
// and one DEL with keys in different parts is refused - so each key gets its
// own DEL, all sent together in one trip (DoMulti).
func (c *ValkeyCache) Delete(ctx context.Context, keys ...string) error {
	cmds := make(valkey.Commands, 0, len(keys))

	for _, key := range keys {
		cmds = append(cmds, c.client.B().Del().Key(key).Build())
	}

	for _, result := range c.client.DoMulti(ctx, cmds...) {
		err := result.Error()

		if err != nil {
			return fmt.Errorf("valkey DEL: %w", err)
		}
	}

	return nil
}
