package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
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

// requestID is the id Lambda gives this call - the same id CloudWatch shows on
// the call's START, END and REPORT lines. Outside Lambda (in the tests) there
// is none, so it returns "".
func requestID(ctx context.Context) string {
	lc, ok := lambdacontext.FromContext(ctx)

	if !ok {
		return ""
	}

	return lc.AwsRequestID
}

// ---------------------------------------------------------------------

// errorBody is the "error" object every error answer shares: the code, the
// message, and the request id, so a customer can quote it and I can find the
// call in CloudWatch. Without an id, request_id is left out, not made up.
func errorBody(ctx context.Context, code, msg string) map[string]any {
	body := map[string]any{
		"code":    code,
		"message": msg,
	}

	id := requestID(ctx)

	if id != "" {
		body["request_id"] = id
	}

	return body
}

// ---------------------------------------------------------------------

// reject is for 4xx: the caller sent something we won't accept. Nothing is
// broken on our side, so it logs at WARN, and answers:
// {"error": {"code": "not_found", "message": "Product not found", "request_id": "..."}}.
func reject(ctx context.Context, status int, code, msg string) (events.APIGatewayProxyResponse, error) {

	slog.Warn(msg, "status", status, "code", code, "request_id", requestID(ctx))

	return respond(status, map[string]any{"error": errorBody(ctx, code, msg)})
}

// ---------------------------------------------------------------------

// rejectValidation is reject's cousin for a failed Validate(): the message
// stays short and fixed, and the broken fields go in details, one entry each,
// instead of being joined into one string a client would have to cut apart.
func rejectValidation(ctx context.Context, problems []string) (events.APIGatewayProxyResponse, error) {

	slog.Warn("Validation failed", "status", http.StatusBadRequest, "code", codeValidationError, "problems", problems, "request_id", requestID(ctx))

	body := errorBody(ctx, codeValidationError, "Validation failed")
	body["details"] = problems

	return respond(http.StatusBadRequest, map[string]any{"error": body})
}

// ---------------------------------------------------------------------

// fail is for 500: something on our side broke. The real error goes to
// CloudWatch; the caller only gets a plain message, so internal details (table
// names, AWS error text) never leak into a response.
//
// The log line answers: which request (request_id), doing what (op), to which
// product (id, "" when the call isn't about one product), and what went wrong
// (err).
func fail(ctx context.Context, op, id string, err error) (events.APIGatewayProxyResponse, error) {

	slog.Error(op+" failed", "op", op, "id", id, "err", err, "request_id", requestID(ctx))

	return respond(http.StatusInternalServerError, map[string]any{"error": errorBody(ctx, codeInternalError, "Internal server error")})
}
