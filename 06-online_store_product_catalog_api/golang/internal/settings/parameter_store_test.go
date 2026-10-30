//go:build unit

package settings

import (
	"context"
	"encoding/json"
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
// Names and Calls record what the SDK requested.
type parameterReply struct {
	Body       string
	StatusCode int
	Names      []string
	Calls      int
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

	return &http.Response{
		StatusCode: p.StatusCode,
		Header:     http.Header{"Content-Type": {"application/x-amz-json-1.1"}},
		Body:       io.NopCloser(strings.NewReader(p.Body)),
	}, nil
}

// ---------------------------------------------------------------------

func newTestParameterStore(reply *parameterReply) ParameterStore {
	client := ssm.New(ssm.Options{
		Region:           "eu-west-1",
		Credentials:      credentials.NewStaticCredentialsProvider("local", "local", ""),
		HTTPClient:       reply,
		RetryMaxAttempts: 1,
	})

	return ParameterStore{Client: client}
}

// ---------------------------------------------------------------------

// Checks one request for both names and conversion of an unordered response.
func TestParameterStoreLoad(t *testing.T) {
	// Arrange
	reply := &parameterReply{
		StatusCode: http.StatusOK,
		Body: `{"Parameters":[
			{"Name":"/test/cache/product-ttl-seconds","Value":"600"},
			{"Name":"/test/cache/enabled","Value":"false"}
		]}`,
	}
	store := newTestParameterStore(reply)

	// Act
	got, err := store.Load(context.Background(), "/test")

	// Assert
	if err != nil {
		t.Fatalf("load settings: %v", err)
	}

	want := Settings{CacheOn: false, ProductTTL: 10 * time.Minute}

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

// Missing and invalid values use defaults without discarding valid values.
func TestParameterStoreLoadDefaults(t *testing.T) {
	cases := []struct {
		name string
		body string
		want Settings
	}{
		{
			name: "both missing",
			body: `{"Parameters":[]}`,
			want: Defaults,
		},
		{
			name: "enabled missing",
			body: `{"Parameters":[{"Name":"/test/cache/product-ttl-seconds","Value":"120"}]}`,
			want: Settings{CacheOn: true, ProductTTL: 2 * time.Minute},
		},
		{
			name: "ttl missing",
			body: `{"Parameters":[{"Name":"/test/cache/enabled","Value":"false"}]}`,
			want: Settings{CacheOn: false, ProductTTL: time.Hour},
		},
		{
			name: "invalid text",
			body: `{"Parameters":[
				{"Name":"/test/cache/enabled","Value":"maybe"},
				{"Name":"/test/cache/product-ttl-seconds","Value":"soon"}
			]}`,
			want: Defaults,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			reply := &parameterReply{Body: tc.body, StatusCode: http.StatusOK}
			store := newTestParameterStore(reply)

			// Act
			got, err := store.Load(context.Background(), "/test")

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

func TestParameterStoreLoadReturnsDefaultsAndErrorWhenAWSFails(t *testing.T) {
	// Arrange
	reply := &parameterReply{
		StatusCode: http.StatusForbidden,
		Body:       `{"__type":"AccessDeniedException","message":"access denied"}`,
	}
	store := newTestParameterStore(reply)

	// Act
	got, err := store.Load(context.Background(), "/test")

	// Assert
	if err == nil {
		t.Fatal("expected an AWS error")
	}

	if got != Defaults {
		t.Errorf("got %+v, want defaults %+v", got, Defaults)
	}
}
