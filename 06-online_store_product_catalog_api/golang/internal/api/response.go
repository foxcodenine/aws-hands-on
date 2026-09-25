package api

import (
	"encoding/json"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
)

// respond is the Go version of the course's create_response: a status code,
// the CORS headers, and the body as JSON. A nil body sends an empty string,
// which 204 No Content needs.
func respond(status int, body any) (events.APIGatewayProxyResponse, error) {
	resp := events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Content-Type":                 "application/json",
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
			"Access-Control-Allow-Headers": "Content-Type, Authorization",
		},
	}

	if body == nil {
		return resp, nil
	}

	b, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayProxyResponse{StatusCode: 500}, err
	}

	resp.Body = string(b)
	return resp, nil
}

// ---------------------------------------------------------------------

// reject is for 4xx: the caller sent something we won't accept. Nothing is
// broken on our side, so it logs at WARN, and answers in the course's error
// shape: {"error": "Product not found"}.
func reject(status int, msg string) (events.APIGatewayProxyResponse, error) {

	slog.Warn(msg, "status", status)

	return respond(status, map[string]string{"error": msg})
}
