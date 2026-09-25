package main

import (
	"06-online_store_product_catalog_api/internal/api"
	"06-online_store_product_catalog_api/internal/logging"
	"06-online_store_product_catalog_api/internal/repository"

	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	logging.Setup()

	handler := api.NewProductHandler(repository.NewProductRepository())

	// Blocks for the life of the execution environment, so nothing after this
	// line runs until Lambda shuts the container down.
	lambda.Start(handler.Update)
}
