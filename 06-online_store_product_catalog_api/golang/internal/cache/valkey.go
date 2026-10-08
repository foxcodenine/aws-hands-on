package cache

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"time"

	"github.com/valkey-io/valkey-go"
)

// This line only checks, when the code compiles, that *ValkeyCache has every
// method Cache needs - the same check as for MemoryCache.
var _ Cache = (*ValkeyCache)(nil)

// A healthy cache answers in about a millisecond. These limits are only for a
// cache that has gone silent: without them, one command could hold a request
// until Lambda's 10 seconds run out. With them, the command fails fast, and the
// cached repository asks DynamoDB instead (step 2c).
const (
	connectTimeout = time.Second            // to connect, when a Lambda starts
	commandTimeout = 500 * time.Millisecond // for each command after that
)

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
//
// useTLS turns on an encrypted connection - the same idea as https. It must be
// on for ElastiCache Serverless, which only accepts encrypted connections: a
// client without TLS doesn't get an error there, it just hangs. It's off for
// the local Valkey in the CI tests, which doesn't use TLS.
func NewValkeyCache(address string, useTLS bool) (*ValkeyCache, error) {

	// Step 1: where to connect, and how long to try.
	option := valkey.ClientOption{
		InitAddress: []string{address},
		Dialer:      net.Dialer{Timeout: connectTimeout},

		// Client-side caching is a valkey-go extra 06 doesn't use. Off, so it
		// works with any Valkey server.
		DisableCache: true,
	}

	// Step 2: encrypt the connection, with Go's safe default TLS settings.
	if useTLS {
		option.TLSConfig = &tls.Config{}
	}

	// Step 3: connect.
	client, err := valkey.NewClient(option)

	if err != nil {
		return nil, fmt.Errorf("connect to valkey at %s: %w", address, err)
	}

	return &ValkeyCache{client: client}, nil
}

// ---------------------------------------------------------------------

// Get sends GET key. Valkey answers "no such key" with a special nil reply,
// which is a miss, not a failure.
//
// Each method starts the same way: context.WithTimeout gives the command
// commandTimeout at most, and cancel (run by defer when the method returns)
// frees that timer straight away.
func (c *ValkeyCache) Get(ctx context.Context, key string) (string, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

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
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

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
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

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
