package main

import (
	"06-online_store_product_catalog_api/internal/api"
	"06-online_store_product_catalog_api/internal/logging"

	"github.com/aws/aws-lambda-go/lambda"
)

// main starts the OPTIONS Lambda for browser CORS checks.
// No product repository or S3 client is needed.
func main() {
	// Step 1: set up JSON logging.
	logging.Setup()

	// Step 2: start Lambda's request loop, using api.Options for each invocation.
	lambda.Start(api.Options)
}
