//go:build !integration

package settings

import (
	"context"
	"errors"
	"testing"
	"time"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// fakeParameters stands in for Parameter Store: plain data, no AWS. Values
// holds what each parameter contains; a name that isn't in it is a parameter
// that doesn't exist. Err, when set, makes the whole call fail, like a
// Parameter Store that can't be reached.
type fakeParameters struct {
	Values map[string]string
	Err    error
}

func (f fakeParameters) Get(ctx context.Context, names []string) (map[string]string, error) {
	if f.Err != nil {
		return nil, f.Err
	}

	return f.Values, nil
}

// The path the tests read from, as CONFIG_PATH would be in a Lambda.
const testPath = "/aws-hands-on/06/test"

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Checks that good values in Parameter Store are used as they are.
func TestReadUsesGoodValues(t *testing.T) {
	// Arrange: Parameter Store holds both settings.
	reader := fakeParameters{Values: map[string]string{
		testPath + "/cache/enabled":             "false",
		testPath + "/cache/product-ttl-seconds": "600",
	}}

	// Act
	got, err := Read(context.Background(), reader, testPath)

	// Assert
	if err != nil {
		t.Fatalf("Read returned an error: %v", err)
	}

	want := Settings{CacheOn: false, ProductTTL: 10 * time.Minute}

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// ---------------------------------------------------------------------

// Checks every kind of value "cache on/off" can hold: good ones are used, and
// anything else gives the default (on).
func TestReadCacheOn(t *testing.T) {
	cases := []struct {
		name    string
		value   string // what Parameter Store holds
		missing bool   // true: the parameter doesn't exist at all
		want    bool
	}{
		{name: "true", value: "true", want: true},
		{name: "false", value: "false", want: false},
		{name: "capitals", value: "FALSE", want: false},
		{name: "spaces around it", value: " false ", want: false},
		{name: "missing", missing: true, want: true},
		{name: "empty", value: "", want: true},
		{name: "a typo", value: "no", want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]string{}

			if !tc.missing {
				values[testPath+"/cache/enabled"] = tc.value
			}

			got, err := Read(context.Background(), fakeParameters{Values: values}, testPath)

			if err != nil {
				t.Fatalf("Read returned an error: %v", err)
			}

			if got.CacheOn != tc.want {
				t.Errorf("CacheOn = %v, want %v", got.CacheOn, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------

// Checks every kind of value the product TTL can hold: good ones are used,
// unusable ones give the default (an hour), and anything outside 1 minute to 1
// day gives the nearest limit.
func TestReadProductTTL(t *testing.T) {
	cases := []struct {
		name    string
		value   string // what Parameter Store holds, in seconds
		missing bool   // true: the parameter doesn't exist at all
		want    time.Duration
	}{
		{name: "ten minutes", value: "600", want: 10 * time.Minute},
		{name: "exactly the lowest", value: "60", want: time.Minute},
		{name: "exactly the highest", value: "86400", want: 24 * time.Hour},
		{name: "missing", missing: true, want: time.Hour},
		{name: "empty", value: "", want: time.Hour},
		{name: "not a number", value: "ten", want: time.Hour},
		{name: "not a whole number", value: "1.5", want: time.Hour},
		{name: "under the lowest", value: "5", want: time.Minute},
		{name: "zero", value: "0", want: time.Minute},
		{name: "negative", value: "-30", want: time.Minute},
		{name: "over the highest", value: "999999", want: 24 * time.Hour},

		// Big enough to overflow if it were turned into a Duration first.
		{name: "huge", value: "10000000000", want: 24 * time.Hour},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]string{}

			if !tc.missing {
				values[testPath+"/cache/product-ttl-seconds"] = tc.value
			}

			got, err := Read(context.Background(), fakeParameters{Values: values}, testPath)

			if err != nil {
				t.Fatalf("Read returned an error: %v", err)
			}

			if got.ProductTTL != tc.want {
				t.Errorf("ProductTTL = %v, want %v", got.ProductTTL, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------

// Checks that when the call itself fails, Read returns the error, along with
// the defaults.
func TestReadReturnsTheErrorWhenParameterStoreFails(t *testing.T) {
	// Arrange: a Parameter Store that can't be reached.
	reader := fakeParameters{Err: errors.New("connection refused")}

	// Act
	got, err := Read(context.Background(), reader, testPath)

	// Assert
	if err == nil {
		t.Fatal("expected an error, got none")
	}

	if got != Defaults {
		t.Errorf("got %+v, want the defaults %+v", got, Defaults)
	}
}
