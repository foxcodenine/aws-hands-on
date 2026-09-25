package api

import (
	"context"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

// Options serves OPTIONS on every path: the browser's CORS preflight check,
// sent before a cross-origin POST, PUT or DELETE. It only has to answer with the
// CORS headers, which respond adds to every response, and an empty body.
//
// A plain function rather than a ProductHandler method, because it never
// touches products.
func Options(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return respond(http.StatusOK, nil)
}
