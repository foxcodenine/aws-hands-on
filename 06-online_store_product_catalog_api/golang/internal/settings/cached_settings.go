package settings

import (
	"context"
	"log/slog"
	"time"
)

// Wait five minutes between attempts to load settings.
const refreshAfter = 5 * time.Minute

// Allow up to one second per load attempt.
const readTimeout = time.Second

// ---------------------------------------------------------------------

// Loader returns usable settings. ParameterStore loads them from AWS;
// tests supply a struct containing Settings and an error.
type Loader interface {
	Load(ctx context.Context, path string) (Settings, error)
}

// ---------------------------------------------------------------------

// CachedSettings remembers settings between requests in one Lambda environment.
type CachedSettings struct {
	loader          Loader    // loads settings from Parameter Store; nil means fixed settings
	path            string    // parameter path from CONFIG_PATH
	current         Settings  // values returned to the repository
	lastReadAttempt time.Time // last load attempt, successful or not
}

// ---------------------------------------------------------------------

// NewCachedSettings starts with defaults and loads settings on the first Get call.
func NewCachedSettings(loader Loader, path string) *CachedSettings {
	return &CachedSettings{
		loader:  loader,
		path:    path,
		current: Defaults,
	}
}

// ---------------------------------------------------------------------

// NewFixedSettings returns settings that never refresh or contact AWS.
// Used in tests and when CONFIG_PATH is empty.
func NewFixedSettings(fixedSettings Settings) *CachedSettings {
	return &CachedSettings{current: fixedSettings}
}

// ---------------------------------------------------------------------

// Get returns the current settings, loading fresh ones when five minutes have passed.
// A failed load keeps the previous settings. Fixed settings never load from AWS.
// The repository passes time.Now(); tests pass a chosen time to avoid waiting.
func (c *CachedSettings) Get(ctx context.Context, now time.Time) Settings {
	// Step 1: fixed settings have no loader.
	if c.loader == nil {
		return c.current
	}

	// Step 2: reuse settings if the last read attempt was less than five minutes ago.
	if now.Sub(c.lastReadAttempt) < refreshAfter {
		return c.current
	}

	// Step 3: even a failed attempt waits five minutes before trying again.
	c.lastReadAttempt = now

	// Step 4: load fresh settings with a one-second limit.
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	fresh, err := c.loader.Load(ctx, c.path)

	if err != nil {
		slog.Warn("settings unreadable, keeping the last ones", "path", c.path, "err", err)

		return c.current
	}

	// Step 5: save and return the updated settings.
	c.current = fresh

	return c.current
}
