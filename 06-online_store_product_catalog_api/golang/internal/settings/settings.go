// The settings package does three things:

// 1. Read the two values from Parameter Store, in one call.
// 2. Check them: Parameter Store holds only text,
//    so "false" becomes false and "600" becomes 10 minutes.
//    A missing or bad value gets its default (cache on, 1 hour).
// 3. Hold them for 5 minutes, so Parameter Store isn't asked on every request.

// Plus one safety rule: if Parameter Store doesn't answer within 1 second,
// it keeps the copy it already has. Reading the settings must never break or slow down a request.

// How it works, with a picture: docs/notes/07-1-configuration.md.

// Three files, one job each, in the order a request goes through them:
//
//	keeper.go           WHEN to ask: at most every 5 minutes, 1 second at most,
//	                    and the last good settings kept if a read fails
//	settings.go         WHAT to ask, and making sense of the answer: the names,
//	                    text turned into Settings, defaults and limits
//	parameter_store.go  TALKING to Parameter Store: names in, raw text out
//
// So a Lambda calls Keeper.Get, which calls Read, which calls ParameterStore.Get.

package settings

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------

// Settings are the two values, ready for Go to use.
type Settings struct {
	CacheOn    bool          // false: reads go straight to DynamoDB
	ProductTTL time.Duration // how long a copy of one product stays in the cache
}

// Defaults are used for any value that's missing or can't be used: the cache
// on, and products kept for an hour, as in lesson 6.
var Defaults = Settings{
	CacheOn:    true,
	ProductTTL: time.Hour,
}

// The product TTL always ends up between these, whatever is typed in
// Parameter Store.
const (
	minProductTTL = time.Minute
	maxProductTTL = 24 * time.Hour
)

// The ends of the two parameters' names. Read puts the path (CONFIG_PATH) in
// front, so in dev the full names are:
//
//	/aws-hands-on/06/dev/cache/enabled
//	/aws-hands-on/06/dev/cache/product-ttl-seconds
const (
	cacheEnabledName = "/cache/enabled"
	productTTLName   = "/cache/product-ttl-seconds"
)

// ---------------------------------------------------------------------

// Reader is what Read needs from Parameter Store: the values of some
// parameters, by name. A parameter that doesn't exist is just left out of the
// map. Two kinds fit it: ParameterStore for the Lambdas, and a plain struct in
// the tests - the same trick as cache.Cache.
type Reader interface {
	Get(ctx context.Context, names []string) (map[string]string, error)
}

// ---------------------------------------------------------------------

// Read asks Parameter Store for both settings in one call and turns them into
// Settings. A value that's missing or can't be used gets its default, so a
// typo in the console can't break the API.
//
// The error is only for "the call itself failed". Defaults come back with it,
// so the settings are usable either way; the caller decides what to do.
func Read(ctx context.Context, reader Reader, path string) (Settings, error) {
	enabledName := path + cacheEnabledName
	ttlName := path + productTTLName
	names := []string{enabledName, ttlName}

	values, err := reader.Get(ctx, names)

	if err != nil {
		return Defaults, err
	}

	result := Settings{
		CacheOn:    parseCacheOn(values[enabledName]),
		ProductTTL: parseProductTTL(values[ttlName]),
	}

	return result, nil
}

// ---------------------------------------------------------------------

// parseCacheOn turns the text "true" or "false" into a bool. Go's ParseBool
// also takes "TRUE", "1", "0" and the like. Anything else - missing, empty, a
// typo - gives the default: on.
func parseCacheOn(text string) bool {
	on, err := strconv.ParseBool(strings.TrimSpace(text))

	if err != nil {
		return Defaults.CacheOn
	}

	return on
}

// ---------------------------------------------------------------------

// parseProductTTL turns a number of seconds, as text, into a time.Duration
// between minProductTTL and maxProductTTL. Missing, empty, or not a whole
// number gives the default: an hour.
//
// The limits are checked on the seconds, before turning them into a
// Duration: a huge number would otherwise overflow and wrap round to a
// negative one.
func parseProductTTL(text string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(text))

	if err != nil {
		return Defaults.ProductTTL
	}

	minSeconds := int(minProductTTL / time.Second)
	maxSeconds := int(maxProductTTL / time.Second)

	if seconds < minSeconds {
		return minProductTTL
	}

	if seconds > maxSeconds {
		return maxProductTTL
	}

	return time.Duration(seconds) * time.Second
}
