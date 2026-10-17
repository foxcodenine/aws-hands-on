package api

import (
	"06-online_store_product_catalog_api/internal/repository"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
)

// Error codes are fixed strings in the JSON response's error.code field.
// Clients check these values; error.message explains the problem in plain words.
const (
	codeBadRequest         = "bad_request"
	codeValidationError    = "validation_error"
	codeNotFound           = "not_found"
	codeConflict           = "conflict"
	codeInternalError      = "internal_error"
	codeServiceUnavailable = "service_unavailable"
)

// ---------------------------------------------------------------------

// respond builds an API Gateway response with a status code and CORS headers.
// It encodes body as JSON, or leaves the response body empty when body is nil.
func respond(status int, body any) (events.APIGatewayProxyResponse, error) {
	// Step 1: set the status code and the JSON/CORS headers used by every response.
	response := events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Content-Type":                 "application/json",
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
			"Access-Control-Allow-Headers": "Content-Type, Authorization",
		},
	}

	// Step 2: if no body was supplied, return the response with an empty body.
	if body == nil {
		return response, nil
	}

	// Step 3: encode the body as JSON.
	// Keep & unescaped so signed URLs are easy to read in the raw JSON.
	var bodyBuffer bytes.Buffer
	encoder := json.NewEncoder(&bodyBuffer)
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(body)

	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500}, err
	}

	// Step 4: remove the trailing newline added by the JSON encoder.
	response.Body = strings.TrimSuffix(bodyBuffer.String(), "\n")

	return response, nil
}

// ---------------------------------------------------------------------

// reject returns a 4xx response for a request the API cannot accept.
// It logs a warning because this is not a server failure.
//
//	{"error": {"code": "not_found", "message": "Product not found", "request_id": "..."}}
func reject(ctx context.Context, status int, code, message string) (events.APIGatewayProxyResponse, error) {
	// Step 1: log the reason and request details as a warning.
	slog.Warn(message, "status", status, "code", code, "request_id", lambdaRequestID(ctx))

	// Step 2: wrap the error fields in an "error" object and build the response.
	return respond(status, map[string]any{"error": errorBody(ctx, code, message)})
}

// ---------------------------------------------------------------------

// rejectValidation returns 400 Bad Request when product input fails validation.
// error.details lists the field problems; error.message stays "Validation failed".
func rejectValidation(ctx context.Context, problems []string) (events.APIGatewayProxyResponse, error) {
	// Step 1: log the field problems and Lambda request ID as a warning.
	slog.Warn("Validation failed", "status", http.StatusBadRequest, "code", codeValidationError, "problems", problems, "request_id", lambdaRequestID(ctx))

	// Step 2: build the shared error fields and add the list of problems.
	body := errorBody(ctx, codeValidationError, "Validation failed")
	body["details"] = problems

	// Step 3: return 400 with the shared JSON error format.
	return respond(http.StatusBadRequest, map[string]any{"error": body})
}

// ---------------------------------------------------------------------

// fail returns 503 for ErrUnavailable, or 500 for other server errors.
// It logs the actual error; the client gets a message without internal details.
// operation names the action; productID is empty for list requests.
func fail(ctx context.Context, operation, productID string, err error) (events.APIGatewayProxyResponse, error) {
	// Step 1: for ErrUnavailable, log a warning and return 503 (try again later).
	if errors.Is(err, repository.ErrUnavailable) {
		slog.Warn(operation+" unavailable", "op", operation, "id", productID, "err", err, "request_id", lambdaRequestID(ctx))

		return respond(http.StatusServiceUnavailable, map[string]any{"error": errorBody(ctx, codeServiceUnavailable, "Service temporarily unavailable. Please try again later.")})
	}

	// Step 2: for any other error, log it as an error and return 500.
	slog.Error(operation+" failed", "op", operation, "id", productID, "err", err, "request_id", lambdaRequestID(ctx))

	return respond(http.StatusInternalServerError, map[string]any{"error": errorBody(ctx, codeInternalError, "Internal server error")})
}

// ---------------------------------------------------------------------

// errorBody builds the fields inside an error response's "error" object.
// It includes code and message, plus the Lambda request ID when available.
func errorBody(ctx context.Context, code, message string) map[string]any {
	// Step 1: add the error code and readable message.
	body := map[string]any{
		"code":    code,
		"message": message,
	}

	// Step 2: add the Lambda request ID only if one is available.
	requestID := lambdaRequestID(ctx)

	if requestID != "" {
		body["request_id"] = requestID
	}

	return body
}

// ---------------------------------------------------------------------

// lambdaRequestID returns the Lambda request ID stored in ctx.
// The ID helps find the same call in CloudWatch logs.
// If ctx has no Lambda details, it returns an empty string.
func lambdaRequestID(ctx context.Context) string {
	lambdaContext, hasLambdaContext := lambdacontext.FromContext(ctx)

	if !hasLambdaContext {
		return ""
	}

	return lambdaContext.AwsRequestID
}
