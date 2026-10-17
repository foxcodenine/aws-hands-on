package main

import (
	"06-online_store_product_catalog_api/internal/api"
	"06-online_store_product_catalog_api/internal/logging"
	"06-online_store_product_catalog_api/internal/repository"
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
)

// main starts the process-image Lambda.
// If startup fails, it logs the error and stops the program.
func main() {
	err := run()

	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
}

// ---------------------------------------------------------------------

// run prepares the handler once at startup, then starts Lambda's event loop.
// Startup errors go back to main.
func run() error {
	// Step 1: set up JSON logging.
	logging.Setup()

	// Step 2: read the Lambda's environment variables.
	// A missing table name stops startup with a clear error.
	tableName := os.Getenv("PRODUCTS_TABLE")

	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	// Optional: Valkey address, used to clear outdated product and list copies.
	// Empty means DynamoDB only.
	cacheEndpoint := os.Getenv("CACHE_ENDPOINT")

	// Optional: cache settings path, passed to the shared repository setup.
	// Photo updates do not read these settings.
	configPath := os.Getenv("CONFIG_PATH")

	// Step 3: create the product repository, with a cache if available.
	repo, err := repository.NewStore(context.Background(), tableName, cacheEndpoint, configPath)

	if err != nil {
		return err
	}

	// Step 4: give the repository to the product handler.
	// No S3 client or bucket setting is needed; photo details come from the event.
	handler := api.NewProductHandler(repo)

	// Step 5: start Lambda's event loop, using handler.ProcessImage for each invocation.
	lambda.Start(handler.ProcessImage)

	return nil
}
