package settings

import (
	"context"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

const (
	refreshInterval = 5 * time.Minute
	loadTimeout     = time.Second
)

// ---------------------------------------------------------------------

// Refresher keeps settings in memory between Parameter Store reads.
// Create one at Lambda startup, then pass it to the cached repository.
// Calls to Current must be made one at a time.
type Refresher struct {
	client      *ssm.Client
	path        string    // shared prefix of the two parameter names
	current     Settings  // last successful values, or defaults
	lastAttempt time.Time // last load attempt, including a failed one
}

// ---------------------------------------------------------------------

// NewRefresher starts with defaults. The first Current call loads Parameter Store.
func NewRefresher(client *ssm.Client, path string) *Refresher {

	return &Refresher{
		client:  client,
		path:    path,
		current: Defaults(),
	}
}

// ---------------------------------------------------------------------

// Current returns the settings, loading them if five minutes have passed.
// Pass time.Now() for now; tests can pass a later time without waiting.
func (r *Refresher) Current(ctx context.Context, now time.Time) Settings {
	
	// Step 1: reuse the settings until the next load is due.
	if !r.lastAttempt.IsZero() && now.Sub(r.lastAttempt) < refreshInterval {
		return r.current
	}

	// Step 2: record the attempt, so failures also wait five minutes before retrying.
	r.lastAttempt = now

	// Step 3: allow up to one second for the Parameter Store read.
	loadCtx, cancel := context.WithTimeout(ctx, loadTimeout)
	defer cancel()

	values, err := Load(loadCtx, r.client, r.path)

	if err != nil {
		slog.WarnContext(ctx, "settings refresh failed", "path", r.path, "err", err)

		return r.current
	}

	// Step 4: keep the newly loaded settings for the next requests.
	r.current = values

	return r.current
}
