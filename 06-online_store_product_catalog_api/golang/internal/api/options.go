package api

import (
	"context"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

// Options answers a browser's CORS preflight request.
// This check asks which API requests the browser may send.
// It returns 200 with CORS headers from respond and an empty body.
// No product repository is needed, so this is not a ProductHandler method.
func Options(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return respond(http.StatusOK, nil)
}
