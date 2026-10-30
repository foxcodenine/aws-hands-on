// Package settings reads the cache options from Parameter Store.
package settings

import "time"

// Settings controls whether product reads use the cache and how long copies last.
type Settings struct {
	CacheEnabled bool          // true: check Valkey before DynamoDB
	ProductTTL   time.Duration // lifetime of a cached product
}

// ---------------------------------------------------------------------

// Defaults returns the values used when parameters are missing or invalid.
func Defaults() Settings {
	return Settings{
		CacheEnabled: true,
		ProductTTL:   time.Hour,
	}
}
