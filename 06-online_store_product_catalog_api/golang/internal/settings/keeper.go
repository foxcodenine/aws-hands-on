// keeper.go holds the Keeper: the thing a Lambda asks for the settings.
//
// The Keeper keeps a copy of the settings in memory. Most of the time it just
// gives that copy back. Every 5 minutes it asks Parameter Store again, to pick
// up any change. If Parameter Store doesn't answer within 1 second, it keeps
// the copy it has.
//
// In this file:
//   - Keeper: the copy of the settings, and when it was last asked for
//   - NewKeeper: makes a Keeper
//   - Always: makes a Keeper that never asks Parameter Store (for the tests)
//   - Get: gives the settings, and asks Parameter Store again when the copy
//     is more than 5 minutes old

package settings

import (
	"context"
	"log/slog"
	"time"
)

// refreshAfter is how long the settings are used before Parameter Store is
// asked again. A change there reaches every warm Lambda within this time.
const refreshAfter = 5 * time.Minute

// readTimeout is the most one read may take. Without it, a Parameter Store
// that doesn't answer would hold the request until Lambda's 10 seconds run
// out. A second, not the cache's 500 ms: a read every 5 minutes often opens a
// fresh connection, like the cache's 1 second to connect.
const readTimeout = time.Second

// ---------------------------------------------------------------------

// Keeper remembers the settings, so Parameter Store is asked at most once
// every 5 minutes, not on every request. Made once in main, like the cache
// connection, it lives as long as the Lambda copy stays warm.
//
// Like the cache, the settings must never fail or slow a request: a read that
// fails keeps the last good settings (the defaults, if there are none yet).
//
// No lock: a Lambda copy handles one request at a time, so two requests never
// use a Keeper at once.
type Keeper struct {
	reader  Reader    // Parameter Store, or the pretend one in the tests; none if made by Always
	path    string    // CONFIG_PATH, e.g. /aws-hands-on/06/dev
	current Settings  // what it remembers: Defaults until a read works
	readAt  time.Time // when it last asked; never at first, so the first call asks
}

// ---------------------------------------------------------------------

func NewKeeper(reader Reader, path string) *Keeper {
	return &Keeper{reader: reader, path: path, current: Defaults}
}

// ---------------------------------------------------------------------

// Always makes a Keeper that holds the settings you give it, and never asks
// Parameter Store for new ones. The tests use it to pick the settings, e.g.
// the cache off:
//
//	settings.Always(settings.Settings{CacheOn: false})
func Always(s Settings) *Keeper {
	return &Keeper{current: s}
}

// ---------------------------------------------------------------------

// Get returns the settings. Most calls just return what it remembers; only
// when that's more than 5 minutes old does it ask Parameter Store again.
//
// now is passed in, not read from the clock here, so a test can say "6
// minutes later" without waiting 6 minutes. The Lambdas pass time.Now().
func (k *Keeper) Get(ctx context.Context, now time.Time) Settings {
	// A Keeper made by Always has nothing to ask.
	if k.reader == nil {
		return k.current
	}

	if now.Sub(k.readAt) < refreshAfter {
		return k.current
	}

	// Set before the read, so a read that fails also waits 5 minutes: while
	// Parameter Store can't be reached, one request in 5 minutes loses a
	// second, not every request.
	k.readAt = now

	// The read gets readTimeout at most; cancel (run by defer when Get
	// returns) frees the timer.
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	fresh, err := Read(ctx, k.reader, k.path)

	if err != nil {
		slog.Warn("settings unreadable, keeping the last ones", "path", k.path, "err", err)

		return k.current
	}

	k.current = fresh

	return k.current
}
