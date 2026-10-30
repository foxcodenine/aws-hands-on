//go:build unit

package settings

import (
	"testing"
	"time"
)

// ---------------------------------------------------------------------

// Checks conversion of valid text and the default for invalid text.
func TestParseCacheOn(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "true", value: "true", want: true},
		{name: "false", value: "false", want: false},
		{name: "capitals", value: "FALSE", want: false},
		{name: "spaces around it", value: " false ", want: false},
		{name: "empty", value: "", want: true},
		{name: "a typo", value: "no", want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseCacheOn(tc.value)

			if got != tc.want {
				t.Errorf("CacheOn = %v, want %v", got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------

// Checks TTL conversion, defaults and limits, including very large numbers.
func TestParseProductTTL(t *testing.T) {
	cases := []struct {
		name  string
		value string // seconds as text
		want  time.Duration
	}{
		{name: "ten minutes", value: "600", want: 10 * time.Minute},
		{name: "exactly the lowest", value: "60", want: time.Minute},
		{name: "exactly the highest", value: "86400", want: 24 * time.Hour},
		{name: "spaces around it", value: " 600 ", want: 10 * time.Minute},
		{name: "empty", value: "", want: time.Hour},
		{name: "not a number", value: "ten", want: time.Hour},
		{name: "not a whole number", value: "1.5", want: time.Hour},
		{name: "under the lowest", value: "5", want: time.Minute},
		{name: "zero", value: "0", want: time.Minute},
		{name: "negative", value: "-30", want: time.Minute},
		{name: "over the highest", value: "999999", want: 24 * time.Hour},

		// Big enough to overflow if it were turned into a Duration first.
		{name: "huge", value: "10000000000", want: 24 * time.Hour},
		{name: "overflows int", value: "9223372036854775808", want: time.Hour},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseProductTTL(tc.value)

			if got != tc.want {
				t.Errorf("ProductTTL = %v, want %v", got, tc.want)
			}
		})
	}
}
