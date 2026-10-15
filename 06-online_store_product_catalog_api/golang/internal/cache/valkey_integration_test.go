//go:build integration

// Runs ValkeyCache against a real Valkey server, not MemoryCache. go test ./...
// skips this file; only go test -tags integration ./... runs it, and only
// somewhere Valkey is actually running (the workflow's service container).
package cache

import (
	"context"
	"os"
	"testing"
	"time"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// newTestCache connects to the Valkey that's already running, without TLS -
// the local container doesn't use it. Every test shares that one Valkey, so
// each test names its keys after itself (keyFor), and they never collide.
func newTestCache(t *testing.T) (*ValkeyCache, context.Context) {
	t.Helper()

	endpoint := os.Getenv("VALKEY_ENDPOINT")

	if endpoint == "" {
		endpoint = "localhost:6379"
	}

	c, err := NewValkeyCache(endpoint, false)

	if err != nil {
		t.Fatalf("connect to valkey: %v", err)
	}

	return c, context.Background()
}

// ---------------------------------------------------------------------

// keyFor gives a key that belongs to this test only, e.g.
// "TestValkeySetAndGet:product".
func keyFor(t *testing.T, name string) string {
	return t.Name() + ":" + name
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Checks that a value saved with Set comes back from Get.
func TestValkeySetAndGet(t *testing.T) {
	c, ctx := newTestCache(t)
	key := keyFor(t, "product")

	err := c.Set(ctx, key, `{"id":"prod_001"}`, time.Minute)

	if err != nil {
		t.Fatalf("Set: %v", err)
	}

	value, found, err := c.Get(ctx, key)

	if err != nil || !found {
		t.Fatalf("Get: found = %v, err = %v; want found", found, err)
	}

	if value != `{"id":"prod_001"}` {
		t.Errorf("value = %q, want what was saved", value)
	}
}

// ---------------------------------------------------------------------

// Checks that a key that was never saved is a miss - not an error. This is
// Valkey's special "nil" answer, turned into found = false.
func TestValkeyGetMissingKeyIsAMiss(t *testing.T) {
	c, ctx := newTestCache(t)

	_, found, err := c.Get(ctx, keyFor(t, "never-saved"))

	if err != nil || found {
		t.Errorf("Get: found = %v, err = %v; want a miss and no error", found, err)
	}
}

// ---------------------------------------------------------------------

// Checks that a saved value is present first, then missing after its TTL.
func TestValkeyKeyExpiresAfterTheTTL(t *testing.T) {
	c, ctx := newTestCache(t)
	key := keyFor(t, "short-lived")

	err := c.Set(ctx, key, "soon gone", time.Second)

	if err != nil {
		t.Fatalf("Set: %v", err)
	}

	_, found, err := c.Get(ctx, key)

	if err != nil || !found {
		t.Fatalf("Get before the TTL: found = %v, err = %v; want found", found, err)
	}

	time.Sleep(1500 * time.Millisecond)

	_, found, err = c.Get(ctx, key)

	if err != nil || found {
		t.Errorf("Get after the TTL: found = %v, err = %v; want a miss", found, err)
	}
}

// ---------------------------------------------------------------------

// Checks that Delete removes several keys at once - each with its own DEL,
// sent together.
func TestValkeyDeleteRemovesSeveralKeys(t *testing.T) {
	c, ctx := newTestCache(t)
	first := keyFor(t, "first")
	second := keyFor(t, "second")

	for _, key := range []string{first, second} {
		err := c.Set(ctx, key, "x", time.Minute)

		if err != nil {
			t.Fatalf("Set %s: %v", key, err)
		}
	}

	err := c.Delete(ctx, first, second)

	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	for _, key := range []string{first, second} {
		_, found, err := c.Get(ctx, key)

		if err != nil || found {
			t.Errorf("Get %s after Delete: found = %v, err = %v; want a miss", key, found, err)
		}
	}
}
