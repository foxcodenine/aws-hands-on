//go:build unit

package settings

import (
	"context"
	"errors"
	"testing"
	"time"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// start is the made-up time each test begins at. The tests move the clock by
// passing start.Add(...) to Get, instead of waiting.
var start = time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC)

// parameters builds what the pretend Parameter Store holds, for both settings.
func parameters(enabled, ttlSeconds string) map[string]string {
	return map[string]string{
		testPath + "/cache/enabled":             enabled,
		testPath + "/cache/product-ttl-seconds": ttlSeconds,
	}
}

// ---------------------------------------------------------------------

// silentParameters stands in for a Parameter Store that never answers: Get
// waits until its time limit runs out. Plain struct, no fields.
type silentParameters struct{}

func (silentParameters) Get(ctx context.Context, names []string) (map[string]string, error) {
	<-ctx.Done()

	return nil, ctx.Err()
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Checks that within 5 minutes Get uses what it remembers. To prove it, the
// pretend Parameter Store is changed after the first read: a read 1 minute
// later still gets the old values.
func TestCachedSettingsUsesItsCopyWithinFiveMinutes(t *testing.T) {
	// Arrange: store is a pointer, so the test can change the pretend
	// Parameter Store after CachedSettings is made, and it sees the change.
	store := &fakeParameters{Values: parameters("true", "600")}
	cachedSettings := NewCachedSettings(store, testPath)
	ctx := context.Background()

	cachedSettings.Get(ctx, start)

	store.Values = parameters("false", "120")

	// Act
	got := cachedSettings.Get(ctx, start.Add(1*time.Minute))

	// Assert
	want := Settings{CacheOn: true, ProductTTL: 10 * time.Minute}

	if got != want {
		t.Errorf("got %+v, want the remembered %+v", got, want)
	}
}

// ---------------------------------------------------------------------

// Checks that after 5 minutes Get asks again, so a change in Parameter Store
// shows.
func TestCachedSettingsAsksAgainAfterFiveMinutes(t *testing.T) {
	// Arrange
	store := &fakeParameters{Values: parameters("true", "600")}
	cachedSettings := NewCachedSettings(store, testPath)
	ctx := context.Background()

	cachedSettings.Get(ctx, start)

	store.Values = parameters("false", "120")

	// Act
	got := cachedSettings.Get(ctx, start.Add(6*time.Minute))

	// Assert
	want := Settings{CacheOn: false, ProductTTL: 2 * time.Minute}

	if got != want {
		t.Errorf("got %+v, want the new %+v", got, want)
	}
}

// ---------------------------------------------------------------------

// Checks what happens when a read fails: the last good settings are kept, the
// next call doesn't ask again straight away, and 5 minutes after the failure
// it does.
func TestCachedSettingsKeepsTheLastSettingsWhenAReadFails(t *testing.T) {
	// Arrange: a good first read, then Parameter Store breaks.
	store := &fakeParameters{Values: parameters("true", "600")}
	cachedSettings := NewCachedSettings(store, testPath)
	ctx := context.Background()

	cachedSettings.Get(ctx, start)

	store.Err = errors.New("timeout")

	old := Settings{CacheOn: true, ProductTTL: 10 * time.Minute}

	// Act and assert, three times.

	// 6 minutes: it asks, the read fails, the old settings are kept.
	got := cachedSettings.Get(ctx, start.Add(6*time.Minute))

	if got != old {
		t.Errorf("after the failed read: got %+v, want the old %+v", got, old)
	}

	// Parameter Store is fixed, with new values.
	store.Err = nil
	store.Values = parameters("false", "120")

	// 7 minutes: only 1 minute after the failure, so it doesn't ask yet.
	got = cachedSettings.Get(ctx, start.Add(7*time.Minute))

	if got != old {
		t.Errorf("1 minute after the failure: got %+v, want the old %+v", got, old)
	}

	// 12 minutes: 6 minutes after the failure, so it asks, and gets the new ones.
	got = cachedSettings.Get(ctx, start.Add(12*time.Minute))

	want := Settings{CacheOn: false, ProductTTL: 2 * time.Minute}

	if got != want {
		t.Errorf("6 minutes after the failure: got %+v, want the new %+v", got, want)
	}
}

// ---------------------------------------------------------------------

// Checks that when the very first read fails, Get gives the defaults.
func TestCachedSettingsGivesTheDefaultsWhenTheFirstReadFails(t *testing.T) {
	// Arrange
	store := &fakeParameters{Err: errors.New("timeout")}
	cachedSettings := NewCachedSettings(store, testPath)

	// Act
	got := cachedSettings.Get(context.Background(), start)

	// Assert
	if got != Defaults {
		t.Errorf("got %+v, want the defaults %+v", got, Defaults)
	}
}

// ---------------------------------------------------------------------

// Checks the 1-second limit: a Parameter Store that never answers doesn't
// hold the request. Without the limit, this test would hang. It takes about a
// second to run.
func TestCachedSettingsGivesUpOnAParameterStoreThatNeverAnswers(t *testing.T) {
	// Arrange
	cachedSettings := NewCachedSettings(silentParameters{}, testPath)

	// Act
	got := cachedSettings.Get(context.Background(), start)

	// Assert
	if got != Defaults {
		t.Errorf("got %+v, want the defaults %+v", got, Defaults)
	}
}

// ---------------------------------------------------------------------

// Checks that Always returns the supplied settings even after the refresh period.
func TestAlwaysKeepsTheSuppliedSettings(t *testing.T) {
	// Arrange
	want := Settings{CacheOn: false, ProductTTL: 2 * time.Minute}
	cachedSettings := Always(want)
	ctx := context.Background()

	// Act
	first := cachedSettings.Get(ctx, start)
	later := cachedSettings.Get(ctx, start.Add(6*time.Minute))

	// Assert
	if first != want {
		t.Errorf("first call: got %+v, want %+v", first, want)
	}

	if later != want {
		t.Errorf("after six minutes: got %+v, want %+v", later, want)
	}
}
