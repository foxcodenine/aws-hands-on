//go:build unit

package api

import (
	"context"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

// Checks that OPTIONS answers 200 with an empty body and the CORS headers -
// the browser's preflight check, sent before a cross-origin POST, PUT or DELETE.
func TestOptionsReturns200WithEmptyBody(t *testing.T) {
	resp, err := Options(context.Background(), events.APIGatewayProxyRequest{})

	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	if resp.Body != "" {
		t.Errorf("Body = %q, want empty", resp.Body)
	}

	allowOrigin := resp.Headers["Access-Control-Allow-Origin"]

	if allowOrigin != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", allowOrigin, "*")
	}

	allowMethods := resp.Headers["Access-Control-Allow-Methods"]

	if allowMethods != "GET, POST, PUT, DELETE, OPTIONS" {
		t.Errorf("Access-Control-Allow-Methods = %q, want %q", allowMethods, "GET, POST, PUT, DELETE, OPTIONS")
	}

	allowHeaders := resp.Headers["Access-Control-Allow-Headers"]

	if allowHeaders != "Content-Type, Authorization" {
		t.Errorf("Access-Control-Allow-Headers = %q, want %q", allowHeaders, "Content-Type, Authorization")
	}
}
