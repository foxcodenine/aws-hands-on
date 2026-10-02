//go:build !integration

package api

import (
	"context"
	"testing"
)

// Without this header a browser refuses to hand the response to the page's
// JavaScript, even though the request itself succeeded.
func TestRespondAddsCORSHeaders(t *testing.T) {
	resp, _ := respond(200, map[string]string{"ok": "yes"})

	if got := resp.Headers["Access-Control-Allow-Origin"]; got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
	}
}

// 204 No Content must have no body at all.
func TestRespondSendsEmptyBodyForNil(t *testing.T) {
	resp, _ := respond(204, nil)

	if resp.Body != "" {
		t.Errorf("Body = %q, want empty", resp.Body)
	}
}

// Checks that reject() wraps the code and message in {"error": {...}}.
func TestRejectUsesTheErrorShape(t *testing.T) {
	resp, _ := reject(context.Background(), 404, codeNotFound, "Product not found")

	want := `{"error":{"code":"not_found","message":"Product not found"}}`
	if resp.Body != want {
		t.Errorf("Body = %s, want %s", resp.Body, want)
	}
}
