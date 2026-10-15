package cache

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"time"

	"github.com/valkey-io/valkey-go"
)

// Check at build time that *ValkeyCache has all methods required by Cache.
// The build fails if a method is missing.
var _ Cache = (*ValkeyCache)(nil)

// Limit how long the cache can keep a request waiting.
// If it takes too long, the cached repository uses DynamoDB instead.
const (
	connectTimeout = time.Second            // time allowed to open a connection
	commandTimeout = 500 * time.Millisecond // time allowed for one cache operation
)

// ---------------------------------------------------------------------

// ValkeyCache reads and writes cached values on a shared Valkey server.
// Lambda uses ElastiCache for Valkey. CI tests use a Valkey container.
type ValkeyCache struct {
	client valkey.Client
}

// ---------------------------------------------------------------------

// NewValkeyCache connects to the Valkey server at address, e.g. "localhost:6379".
// Each Lambda creates one client at startup and reuses it for later requests.
// useTLS enables encryption: true for ElastiCache Serverless,
// false for the Valkey container used in CI.
func NewValkeyCache(address string, useTLS bool) (*ValkeyCache, error) {

	// Step 1: set the server address and connection timeout.
	clientOptions := valkey.ClientOption{
		InitAddress: []string{address},
		Dialer:      net.Dialer{Timeout: connectTimeout},

		// Turn off valkey-go's extra cache inside the client.
		// Product data is cached on the shared Valkey server.
		DisableCache: true,
	}

	// Step 2: enable encryption if useTLS is true.
	if useTLS {
		clientOptions.TLSConfig = &tls.Config{}
	}

	// Step 3: connect to Valkey and return the cache.
	client, err := valkey.NewClient(clientOptions)

	if err != nil {
		return nil, fmt.Errorf("connect to valkey at %s: %w", address, err)
	}

	return &ValkeyCache{client: client}, nil
}

// ---------------------------------------------------------------------

// Get reads the cached value for key from Valkey.
// A missing or expired key returns found = false and no error.
func (c *ValkeyCache) Get(ctx context.Context, key string) (string, bool, error) {

	// Step 1: limit the read to commandTimeout.
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel() // clean up the timeout when this method returns

	// Step 2: build the GET command for this key.
	cmd := c.client.B().Get().Key(key).Build()

	// Step 3: send the command and read the value as a string.
	value, err := c.client.Do(ctx, cmd).ToString()

	// Step 4: handle a missing or expired key.
	if valkey.IsValkeyNil(err) {
		return "", false, nil
	}

	// Step 5: return an error if reading from Valkey failed.
	if err != nil {
		return "", false, fmt.Errorf("valkey GET %s: %w", key, err)
	}

	// Step 6: return the value with found = true.
	return value, true, nil
}

// ---------------------------------------------------------------------

// Set stores value under key for ttl (time to live).
// Valkey expires the value automatically when that time passes.
func (c *ValkeyCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	// Step 1: limit the write to commandTimeout.
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel() // clean up the timeout when this method returns

	// Step 2: build the SET command with the value and expiry time.
	cmd := c.client.B().Set().Key(key).Value(value).Ex(ttl).Build()

	// Step 3: send the command and check for failure.
	err := c.client.Do(ctx, cmd).Error()

	if err != nil {
		return fmt.Errorf("valkey SET %s: %w", key, err)
	}

	// Step 4: return nil to indicate success.
	return nil
}

// ---------------------------------------------------------------------

// Delete removes the given keys from Valkey.
// A cluster rejects one DEL that spans different key groups (hash slots).
// Use one DEL per key, sent together with DoMulti.
func (c *ValkeyCache) Delete(ctx context.Context, keys ...string) error {

	// Step 1: limit the delete operation to commandTimeout.
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel() // clean up the timeout when this method returns

	// Step 2: build a separate DEL command for each key.
	cmds := make(valkey.Commands, 0, len(keys))

	for _, key := range keys {
		cmds = append(cmds, c.client.B().Del().Key(key).Build())
	}

	// Step 3: send the commands together and check each result for failure.
	for _, result := range c.client.DoMulti(ctx, cmds...) {
		err := result.Error()

		if err != nil {
			return fmt.Errorf("valkey DEL: %w", err)
		}
	}

	// Step 4: return nil to indicate success.
	return nil
}
