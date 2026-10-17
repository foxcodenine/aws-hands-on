//go:build unit

package api

import (
	"context"
	"testing"
)

// Without this header a browser refuses to hand the response to the page's
// JavaScript, even though the request itself succeeded.
func TestRespondAddsCORSHeaders(t *testing.T) {
	resp, err := respond(200, map[string]string{"ok": "yes"})

	if err != nil {
		t.Fatal(err)
	}

	allowOrigin := resp.Headers["Access-Control-Allow-Origin"]

	if allowOrigin != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", allowOrigin, "*")
	}
}

// ---------------------------------------------------------------------

// 204 No Content must have no body at all.
func TestRespondSendsEmptyBodyForNil(t *testing.T) {
	resp, err := respond(204, nil)

	if err != nil {
		t.Fatal(err)
	}

	if resp.Body != "" {
		t.Errorf("Body = %q, want empty", resp.Body)
	}
}

// ---------------------------------------------------------------------

func TestRespondReturns500WhenJSONEncodingFails(t *testing.T) {
	// Arrange: a channel cannot be encoded as JSON.
	body := make(chan int)

	// Act
	resp, err := respond(200, body)

	// Assert
	if err == nil {
		t.Fatal("expected a JSON encoding error")
	}

	if resp.StatusCode != 500 {
		t.Errorf("StatusCode = %d, want 500", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that reject() wraps the code and message in {"error": {...}}.
func TestRejectUsesTheErrorShape(t *testing.T) {
	resp, err := reject(context.Background(), 404, codeNotFound, "Product not found")

	if err != nil {
		t.Fatal(err)
	}

	want := `{"error":{"code":"not_found","message":"Product not found"}}`

	if resp.Body != want {
		t.Errorf("Body = %s, want %s", resp.Body, want)
	}
}
