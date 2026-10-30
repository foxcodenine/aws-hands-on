// Package settings provides the cache on/off switch and product cache lifetime.
package settings

import (
	"strconv"
	"strings"
	"time"
)

// Settings controls product caching in the repository.
type Settings struct {
	CacheOn    bool          // false: read directly from DynamoDB
	ProductTTL time.Duration // how long a product copy stays in the cache
}

// Defaults applies when settings are missing or invalid.
var Defaults = Settings{
	CacheOn:    true,
	ProductTTL: time.Hour,
}

// Product copies stay cached for at least one minute and at most 24 hours.
const (
	minTTLSeconds = 60
	maxTTLSeconds = 86400
)

// ---------------------------------------------------------------------

// parseCacheOn converts text to a bool, using the default for invalid text.
func parseCacheOn(text string) bool {
	on, err := strconv.ParseBool(strings.TrimSpace(text))

	if err != nil {
		return Defaults.CacheOn
	}

	return on
}

// ---------------------------------------------------------------------

// parseProductTTL converts seconds to a duration, applying defaults and limits.
func parseProductTTL(text string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(text))

	if err != nil {
		return Defaults.ProductTTL
	}

	// Apply limits before converting to time.Duration to avoid overflow.
	if seconds < minTTLSeconds {
		seconds = minTTLSeconds
	}

	if seconds > maxTTLSeconds {
		seconds = maxTTLSeconds
	}

	return time.Duration(seconds) * time.Second
}
