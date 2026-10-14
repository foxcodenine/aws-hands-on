// keeper.go holds the Keeper, which remembers the settings for 5 minutes.

package settings

import (
	"context"
	"log/slog"
	"time"
)

// After 5 minutes, the Keeper asks Parameter Store again, to pick up any
// change.
const refreshAfter = 5 * time.Minute

// If Parameter Store hasn't answered after 1 second, the Keeper stops waiting
// and uses the settings it already has.
const readTimeout = time.Second

// ---------------------------------------------------------------------

// Keeper remembers the settings, so a Lambda doesn't ask Parameter Store on
// every request. Each Lambda makes one when it starts. The first request asks
// Parameter Store. For the next 5 minutes, requests get the remembered
// settings. After that, the next request asks again.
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

// Get gives the settings. Usually it just returns the remembered ones; if
// they were read more than 5 minutes ago, it asks Parameter Store first.
//
// The time comes in as now, instead of being read inside, so a test can
// pretend 6 minutes have passed without waiting. The Lambdas pass time.Now().
func (k *Keeper) Get(ctx context.Context, now time.Time) Settings {
	// A Keeper made by Always has nothing to ask.
	if k.reader == nil {
		return k.current
	}

	// Read less than 5 minutes ago: use the remembered settings.
	if now.Sub(k.readAt) < refreshAfter {
		return k.current
	}

	// Note the time before asking. Then, if the read fails, the Keeper still
	// waits 5 minutes before trying again, instead of trying (and waiting 1
	// second) on every request.
	k.readAt = now

	// Stop waiting for Parameter Store after 1 second.
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	fresh, err := Read(ctx, k.reader, k.path)

	// The read failed: keep using the settings from last time.
	if err != nil {
		slog.Warn("settings unreadable, keeping the last ones", "path", k.path, "err", err)

		return k.current
	}

	k.current = fresh

	return k.current
}
