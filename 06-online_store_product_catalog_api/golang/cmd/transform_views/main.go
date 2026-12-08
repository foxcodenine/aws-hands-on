// This file sets up the DynamoDB repository and starts the Firehose transform Lambda.
// See transform.go for how the Lambda processes each batch of product views.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"06-online_store_product_catalog_api/internal/logging"
	"06-online_store_product_catalog_api/internal/repository"

	"github.com/aws/aws-lambda-go/lambda"
)

// main starts the transform Lambda and logs startup errors.
func main() {
	logging.Setup()
	err := run()

	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
}

// ----

// run creates the product repository once and gives it to the Firehose handler.
func run() error {
	// Step 1. Read the name of the products table.
	tableName := os.Getenv("PRODUCTS_TABLE")

	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	// Step 2. Create the product repository. Empty cache settings mean DynamoDB only.
	products, err := repository.NewStore(context.Background(), tableName, "", "")

	if err != nil {
		return err
	}

	// Step 3. Start the handler that Firehose calls for each batch.
	transformer := viewTransformer{products: products}
	lambda.Start(transformer.transformViews)
	return nil
}
