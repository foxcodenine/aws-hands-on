//go:build !integration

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
	if got := resp.Headers["Access-Control-Allow-Origin"]; got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
	}
}
