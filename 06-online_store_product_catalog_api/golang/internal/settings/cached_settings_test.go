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

// Tests pass a chosen time to Get instead of waiting for five minutes.
var start = time.Date(2026, 10, 14, 10, 0, 0, 0, time.UTC)

const testPath = "/aws-hands-on/06/test"

// fakeSettings supplies settings without AWS and counts load attempts.
type fakeSettings struct {
	Values Settings
	Err    error
	Calls  int
	Path   string
}

func (f *fakeSettings) Load(ctx context.Context, path string) (Settings, error) {
	f.Calls++
	f.Path = path

	return f.Values, f.Err
}

// ---------------------------------------------------------------------

// silentSettings waits until the load's context expires.
type silentSettings struct{}

func (silentSettings) Load(ctx context.Context, path string) (Settings, error) {
	<-ctx.Done()

	return Settings{}, ctx.Err()
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Changing the loader's values does not affect settings within five minutes.
func TestCachedSettingsUsesItsCopyWithinFiveMinutes(t *testing.T) {
	// Arrange
	want := Settings{CacheOn: true, ProductTTL: 10 * time.Minute}
	store := &fakeSettings{Values: want}
	cachedSettings := NewCachedSettings(store, testPath)
	ctx := context.Background()

	first := cachedSettings.Get(ctx, start)

	store.Values = Settings{CacheOn: false, ProductTTL: 2 * time.Minute}

	// Act
	got := cachedSettings.Get(ctx, start.Add(5*time.Minute-time.Second))

	// Assert
	if first != want {
		t.Errorf("first load: got %+v, want %+v", first, want)
	}

	if got != want {
		t.Errorf("got %+v, want the remembered %+v", got, want)
	}

	if store.Calls != 1 {
		t.Errorf("load calls = %d, want 1", store.Calls)
	}

	if store.Path != testPath {
		t.Errorf("parameter path = %q, want %q", store.Path, testPath)
	}
}

// ---------------------------------------------------------------------

// At five minutes, Get loads the updated values.
func TestCachedSettingsAsksAgainAfterFiveMinutes(t *testing.T) {
	// Arrange
	store := &fakeSettings{Values: Settings{CacheOn: true, ProductTTL: 10 * time.Minute}}
	cachedSettings := NewCachedSettings(store, testPath)
	ctx := context.Background()

	cachedSettings.Get(ctx, start)

	store.Values = Settings{CacheOn: false, ProductTTL: 2 * time.Minute}

	// Act
	got := cachedSettings.Get(ctx, start.Add(5*time.Minute))

	// Assert
	want := Settings{CacheOn: false, ProductTTL: 2 * time.Minute}

	if got != want {
		t.Errorf("got %+v, want the new %+v", got, want)
	}

	if store.Calls != 2 {
		t.Errorf("load calls = %d, want 2", store.Calls)
	}
}

// ---------------------------------------------------------------------

// A failed refresh keeps the old settings and delays the next attempt.
func TestCachedSettingsKeepsTheLastSettingsWhenAReadFails(t *testing.T) {
	// Arrange: a good first read, then Parameter Store breaks.
	store := &fakeSettings{Values: Settings{CacheOn: true, ProductTTL: 10 * time.Minute}}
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

	if store.Calls != 2 {
		t.Errorf("load calls after failure = %d, want 2", store.Calls)
	}

	// Parameter Store is fixed, with new values.
	store.Err = nil
	store.Values = Settings{CacheOn: false, ProductTTL: 2 * time.Minute}

	// 7 minutes: only 1 minute after the failure, so it doesn't ask yet.
	got = cachedSettings.Get(ctx, start.Add(7*time.Minute))

	if got != old {
		t.Errorf("1 minute after the failure: got %+v, want the old %+v", got, old)
	}

	if store.Calls != 2 {
		t.Errorf("load calls before next refresh = %d, want 2", store.Calls)
	}

	// 12 minutes: 6 minutes after the failure, so it asks, and gets the new ones.
	got = cachedSettings.Get(ctx, start.Add(12*time.Minute))

	want := Settings{CacheOn: false, ProductTTL: 2 * time.Minute}

	if got != want {
		t.Errorf("6 minutes after the failure: got %+v, want the new %+v", got, want)
	}

	if store.Calls != 3 {
		t.Errorf("load calls after recovery = %d, want 3", store.Calls)
	}
}

// ---------------------------------------------------------------------

// Checks that when the very first read fails, Get gives the defaults.
func TestCachedSettingsGivesTheDefaultsWhenTheFirstReadFails(t *testing.T) {
	// Arrange
	store := &fakeSettings{Err: errors.New("timeout")}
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
	cachedSettings := NewCachedSettings(silentSettings{}, testPath)

	// Act
	got := cachedSettings.Get(context.Background(), start)

	// Assert
	if got != Defaults {
		t.Errorf("got %+v, want the defaults %+v", got, Defaults)
	}
}

// ---------------------------------------------------------------------

// Checks that fixed settings stay unchanged after the refresh period.
func TestFixedSettingsKeepsTheSuppliedSettings(t *testing.T) {
	// Arrange
	want := Settings{CacheOn: false, ProductTTL: 2 * time.Minute}
	cachedSettings := NewFixedSettings(want)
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
