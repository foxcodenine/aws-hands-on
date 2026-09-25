package main

import (
	"06-online_store_product_catalog_api/internal/api"
	"06-online_store_product_catalog_api/internal/logging"

	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	logging.Setup()

	// Blocks for the life of the execution environment, so nothing after this
	// line runs until Lambda shuts the container down.
	lambda.Start(api.Options)
}
