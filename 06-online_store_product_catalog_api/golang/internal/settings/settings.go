// Package settings reads cache settings from AWS Parameter Store.
// It checks the values and uses defaults for missing or invalid ones.
// Settings are reused for five minutes to avoid an AWS call on every request.
package settings

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------

// Settings holds the cache options used by the product repository.
type Settings struct {
	CacheOn    bool          // false: read directly from DynamoDB
	ProductTTL time.Duration // how long a product copy stays in the cache
}

// Defaults provides values for missing or invalid settings:
// cache enabled, with product copies kept for one hour.
var Defaults = Settings{
	CacheOn:    true,
	ProductTTL: time.Hour,
}

// Limit how long a product copy can stay in the cache.
// Values below one minute use one minute; values above 24 hours use 24 hours.
const (
	minProductTTL = time.Minute
	maxProductTTL = 24 * time.Hour
)

// Read adds these endings to CONFIG_PATH to get the full parameter names.
// For example: /aws-hands-on/06/dev + /cache/enabled.
const (
	cacheEnabledName = "/cache/enabled"             // whether the cache is on
	productTTLName   = "/cache/product-ttl-seconds" // how long to keep a product copy, in seconds
)

// ---------------------------------------------------------------------

// Reader reads parameter values by name.
// ParameterStore reads from AWS; unit tests use a fake reader instead.
type Reader interface {
	// Get returns a map of parameter names to their text values.
	// Missing parameters are left out. A failed read returns an error.
	Get(ctx context.Context, names []string) (map[string]string, error)
}

// ---------------------------------------------------------------------

// Read loads two settings through reader:
//   - CacheOn: whether product reads check the cache before DynamoDB.
//   - ProductTTL: how long a product copy stays in the cache.
//
// It converts the text values into a bool and a time.Duration.
// It applies defaults and TTL limits. If the read fails, it returns Defaults
// and the error.
func Read(ctx context.Context, reader Reader, path string) (Settings, error) {

	// Step 1: build the full parameter names using path (CONFIG_PATH).
	enabledName := path + cacheEnabledName
	ttlName := path + productTTLName
	names := []string{enabledName, ttlName}

	// Step 2: read both values in one call. Return defaults if the call fails.
	values, err := reader.Get(ctx, names)

	if err != nil {
		return Defaults, err
	}

	// Step 3: convert the text values into a bool and a duration.
	result := Settings{
		CacheOn:    parseCacheOn(values[enabledName]),
		ProductTTL: parseProductTTL(values[ttlName]),
	}

	return result, nil
}

// ---------------------------------------------------------------------

// parseCacheOn converts text such as "true" or "false" into a bool.
// It ignores spaces around the value.
// Missing or invalid text uses Defaults.CacheOn.
func parseCacheOn(text string) bool {
	on, err := strconv.ParseBool(strings.TrimSpace(text))

	if err != nil {
		return Defaults.CacheOn
	}

	return on
}

// ---------------------------------------------------------------------

// parseProductTTL converts seconds stored as text into a time.Duration.
// Text that cannot be read as an int uses Defaults.ProductTTL.
// Numbers outside the TTL limits use the nearest limit.
func parseProductTTL(text string) time.Duration {
	// Step 1: remove surrounding spaces and read the number of seconds.
	seconds, err := strconv.Atoi(strings.TrimSpace(text))

	if err != nil {
		return Defaults.ProductTTL
	}

	// Step 2: express both TTL limits in seconds for comparison.
	minSeconds := int(minProductTTL / time.Second)
	maxSeconds := int(maxProductTTL / time.Second)

	// Step 3: keep the number within the limits before converting it.
	// This prevents a large number from overflowing time.Duration.
	if seconds < minSeconds {
		return minProductTTL
	}

	if seconds > maxSeconds {
		return maxProductTTL
	}

	// Step 4: convert the allowed number of seconds into a duration.
	return time.Duration(seconds) * time.Second
}
