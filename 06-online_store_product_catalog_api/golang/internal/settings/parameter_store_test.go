//go:build unit

package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// parameterReply gives the SDK a fixed HTTP response without contacting AWS.
type parameterReply struct {
	Body          string
	StatusCode    int
	Names         []string // parameter names requested by the SDK
	Calls         int
	WaitForCancel bool      // simulate a read that waits until its context ends
	Deadline      time.Time // deadline received by the SDK
}

func (p *parameterReply) Do(request *http.Request) (*http.Response, error) {
	var input struct {
		Names []string
	}

	err := json.NewDecoder(request.Body).Decode(&input)

	if err != nil {
		return nil, err
	}

	p.Names = input.Names
	p.Calls++
	p.Deadline, _ = request.Context().Deadline()

	if p.WaitForCancel {
		<-request.Context().Done()

		return nil, request.Context().Err()
	}

	return &http.Response{
		StatusCode: p.StatusCode,
		Header:     http.Header{"Content-Type": {"application/x-amz-json-1.1"}},
		Body:       io.NopCloser(strings.NewReader(p.Body)),
	}, nil
}

// ---------------------------------------------------------------------

func newTestClient(reply *parameterReply) *ssm.Client {
	return ssm.New(ssm.Options{
		Region:           "eu-west-1",
		Credentials:      credentials.NewStaticCredentialsProvider("local", "local", ""),
		HTTPClient:       reply,
		RetryMaxAttempts: 1,
	})
}

// ---------------------------------------------------------------------

// Checks the requested names, a single AWS call and conversion by parameter name.
func TestLoad(t *testing.T) {
	// Arrange: AWS returns the parameters in a different order from the request.
	reply := &parameterReply{
		StatusCode: http.StatusOK,
		Body: `{"Parameters":[
			{"Name":"/test/cache/product-ttl-seconds","Value":"600"},
			{"Name":"/test/cache/enabled","Value":"false"}
		]}`,
	}
	client := newTestClient(reply)

	// Act
	got, err := Load(context.Background(), client, "/test")

	// Assert
	if err != nil {
		t.Fatalf("load settings: %v", err)
	}

	want := Settings{CacheEnabled: false, ProductTTL: 10 * time.Minute}

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	wantNames := []string{"/test/cache/enabled", "/test/cache/product-ttl-seconds"}

	if !slices.Equal(reply.Names, wantNames) {
		t.Errorf("requested names = %v, want %v", reply.Names, wantNames)
	}

	if reply.Calls != 1 {
		t.Errorf("AWS calls = %d, want 1", reply.Calls)
	}
}

// ---------------------------------------------------------------------

// Checks that missing or invalid parameters use defaults independently.
func TestLoadDefaults(t *testing.T) {
	cases := []struct {
		name string
		body string
		want Settings
	}{
		{
			name: "both missing",
			body: `{"Parameters":[]}`,
			want: Settings{CacheEnabled: true, ProductTTL: time.Hour},
		},
		{
			name: "enabled missing",
			body: `{"Parameters":[{"Name":"/test/cache/product-ttl-seconds","Value":"120"}]}`,
			want: Settings{CacheEnabled: true, ProductTTL: 2 * time.Minute},
		},
		{
			name: "ttl missing",
			body: `{"Parameters":[{"Name":"/test/cache/enabled","Value":"false"}]}`,
			want: Settings{CacheEnabled: false, ProductTTL: time.Hour},
		},
		{
			name: "invalid enabled",
			body: `{"Parameters":[
				{"Name":"/test/cache/enabled","Value":"maybe"},
				{"Name":"/test/cache/product-ttl-seconds","Value":"120"}
			]}`,
			want: Settings{CacheEnabled: true, ProductTTL: 2 * time.Minute},
		},
		{
			name: "invalid ttl",
			body: `{"Parameters":[
				{"Name":"/test/cache/enabled","Value":"false"},
				{"Name":"/test/cache/product-ttl-seconds","Value":"soon"}
			]}`,
			want: Settings{CacheEnabled: false, ProductTTL: time.Hour},
		},
		{
			name: "empty values",
			body: `{"Parameters":[
				{"Name":"/test/cache/enabled","Value":""},
				{"Name":"/test/cache/product-ttl-seconds","Value":""}
			]}`,
			want: Settings{CacheEnabled: true, ProductTTL: time.Hour},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			reply := &parameterReply{Body: tc.body, StatusCode: http.StatusOK}
			client := newTestClient(reply)

			// Act
			got, err := Load(context.Background(), client, "/test")

			// Assert
			if err != nil {
				t.Fatalf("load settings: %v", err)
			}

			if got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------

func TestLoadProductTTL(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  time.Duration
	}{
		{name: "minimum", value: "60", want: time.Minute},
		{name: "maximum", value: "86400", want: 24 * time.Hour},
		{name: "surrounding spaces", value: " 600 ", want: 10 * time.Minute},
		{name: "below minimum", value: "5", want: time.Minute},
		{name: "zero", value: "0", want: time.Minute},
		{name: "negative", value: "-30", want: time.Minute},
		{name: "above maximum", value: "86401", want: 24 * time.Hour},
		{name: "large number", value: "10000000000", want: 24 * time.Hour},
		{name: "integer overflow", value: "9223372036854775808", want: time.Hour},
		{name: "fraction", value: "1.5", want: time.Hour},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			body := fmt.Sprintf(`{"Parameters":[{"Name":"/test/cache/product-ttl-seconds","Value":%q}]}`, tc.value)
			reply := &parameterReply{Body: body, StatusCode: http.StatusOK}
			client := newTestClient(reply)

			// Act
			got, err := Load(context.Background(), client, "/test")

			// Assert
			if err != nil {
				t.Fatalf("load settings: %v", err)
			}

			if got.ProductTTL != tc.want {
				t.Errorf("ProductTTL = %v, want %v", got.ProductTTL, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------

func TestLoadReturnsDefaultsAndErrorWhenAWSFails(t *testing.T) {
	// Arrange
	reply := &parameterReply{
		StatusCode: http.StatusForbidden,
		Body:       `{"__type":"AccessDeniedException","message":"access denied"}`,
	}
	client := newTestClient(reply)

	// Act
	got, err := Load(context.Background(), client, "/test")

	// Assert
	if err == nil {
		t.Fatal("expected an AWS error")
	}

	want := Settings{CacheEnabled: true, ProductTTL: time.Hour}

	if got != want {
		t.Errorf("got %+v, want defaults %+v", got, want)
	}
}
