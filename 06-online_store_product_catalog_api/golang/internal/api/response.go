package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

// respond is the Go version of the course's create_response: a status code,
// the CORS headers, and the body as JSON. A nil body sends an empty string,
// which 204 No Content needs.
func respond(status int, body any) (events.APIGatewayProxyResponse, error) {
	// Step 1: the status code and the headers every response carries.
	resp := events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Content-Type":                 "application/json",
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
			"Access-Control-Allow-Headers": "Content-Type, Authorization",
		},
	}

	// Step 2: no body - send it as it is, with an empty body.
	if body == nil {
		return resp, nil
	}

	// Step 3: the body as JSON.
	b, err := json.Marshal(body)

	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500}, err
	}

	resp.Body = string(b)

	return resp, nil
}

// ---------------------------------------------------------------------

// The error codes every response uses. code is for a program to check
// (never changes wording); message next to it is for a person to read.
const (
	codeBadRequest      = "bad_request"
	codeValidationError = "validation_error"
	codeNotFound        = "not_found"
	codeConflict        = "conflict"
	codeInternalError   = "internal_error"
)

// ---------------------------------------------------------------------

// reject is for 4xx: the caller sent something we won't accept. Nothing is
// broken on our side, so it logs at WARN, and answers:
// {"error": {"code": "not_found", "message": "Product not found"}}.
func reject(status int, code, msg string) (events.APIGatewayProxyResponse, error) {

	slog.Warn(msg, "status", status, "code", code)

	return respond(status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}

// ---------------------------------------------------------------------

// rejectValidation is reject's cousin for a failed Validate(): the message
// stays short and fixed, and the broken fields go in details, one entry each,
// instead of being joined into one string a client would have to cut apart.
func rejectValidation(problems []string) (events.APIGatewayProxyResponse, error) {

	slog.Warn("Validation failed", "status", http.StatusBadRequest, "code", codeValidationError, "problems", problems)

	return respond(http.StatusBadRequest, map[string]any{
		"error": map[string]any{
			"code":    codeValidationError,
			"message": "Validation failed",
			"details": problems,
		},
	})
}

// ---------------------------------------------------------------------

// fail is for 500: something on our side broke. The real error goes to
// CloudWatch; the caller only gets a plain message, so internal details (table
// names, AWS error text) never leak into a response.
func fail(msg string, err error) (events.APIGatewayProxyResponse, error) {

	slog.Error(msg, "err", err)

	return respond(http.StatusInternalServerError, map[string]any{
		"error": map[string]string{
			"code":    codeInternalError,
			"message": "Internal server error",
		},
	})
}
