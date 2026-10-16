// cached_settings.go holds CachedSettings, which remembers settings for 5 minutes.

package settings

import (
	"context"
	"log/slog"
	"time"
)

// Reuse settings for five minutes before trying to read them again.
// The next request after this time asks Parameter Store for updated values.
const refreshAfter = 5 * time.Minute

// Allow up to one second for a Parameter Store read.
// If it fails or times out, keep the current settings.
const readTimeout = time.Second

// ---------------------------------------------------------------------

// CachedSettings keeps settings in memory to avoid reading Parameter Store
// on every request.
type CachedSettings struct {
	reader          Reader    // reads parameter values; nil when created by Always
	path            string    // prefix for parameter names, from CONFIG_PATH
	current         Settings  // settings currently in use
	lastReadAttempt time.Time // time of the last read attempt; zero before the first attempt
}

// ---------------------------------------------------------------------

// NewCachedSettings starts with Defaults and stores the reader and parameter path.
// It reads the settings on the first Get call, not during creation.
func NewCachedSettings(reader Reader, path string) *CachedSettings {
	return &CachedSettings{reader: reader, path: path, current: Defaults}
}

// ---------------------------------------------------------------------

// Always creates fixed settings: Get returns fixedSettings without reading
// Parameter Store.
// Unit tests use it to choose settings. NewStore uses it for defaults when
// CONFIG_PATH is not set.
func Always(fixedSettings Settings) *CachedSettings {
	return &CachedSettings{current: fixedSettings}
}

// ---------------------------------------------------------------------

// Get returns the saved settings, refreshing them when needed.
// It reads on first use and after refreshAfter, unless created by Always.
// If reading fails, it keeps the saved settings.
//
// Passing now lets unit tests check refresh timing without waiting.
// The repository passes time.Now().
func (c *CachedSettings) Get(ctx context.Context, now time.Time) Settings {
	// Step 1: return fixed settings when created by Always.
	if c.reader == nil {
		return c.current
	}

	// Step 2: reuse settings if the last read attempt was less than five minutes ago.
	if now.Sub(c.lastReadAttempt) < refreshAfter {
		return c.current
	}

	// Step 3: record this attempt before reading.
	// A failed read also waits five minutes before retrying, so it does not
	// delay every request with another attempt.
	c.lastReadAttempt = now

	// Step 4: limit the read to readTimeout (one second).
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	// Step 5: read updated settings. On failure, log it and keep the saved ones.
	fresh, err := Read(ctx, c.reader, c.path)

	if err != nil {
		slog.Warn("settings unreadable, keeping the last ones", "path", c.path, "err", err)

		return c.current
	}

	// Step 6: save and return the updated settings.
	c.current = fresh

	return c.current
}
