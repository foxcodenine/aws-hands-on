package main

import (
	"06-online_store_product_catalog_api/internal/api"
	"06-online_store_product_catalog_api/internal/logging"
	"06-online_store_product_catalog_api/internal/repository"
	"06-online_store_product_catalog_api/internal/storage"
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
)

// main starts the image-url Lambda.
// If startup fails, it logs the error and stops the program.
func main() {
	err := run()

	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
}

// ---------------------------------------------------------------------

// run prepares the handler once at startup, then starts Lambda's request loop.
// Startup errors go back to main.
func run() error {
	// Step 1: set up JSON logging.
	logging.Setup()

	// Step 2: read the Lambda's environment variables.
	// A missing table or bucket name stops startup with a clear error.
	tableName := os.Getenv("PRODUCTS_TABLE")

	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	bucket := os.Getenv("PRODUCT_IMAGES_BUCKET")

	if bucket == "" {
		return errors.New("PRODUCT_IMAGES_BUCKET is not set")
	}

	// Optional: the Valkey cache address. Empty means DynamoDB only.
	cacheEndpoint := os.Getenv("CACHE_ENDPOINT")

	// Optional: the cache settings path in Parameter Store.
	// Empty uses defaults without reading Parameter Store.
	configPath := os.Getenv("CONFIG_PATH")

	// Step 3: create the product repository, with a cache if available.
	// The handler reads the product's saved photo key to create its download link.
	repo, err := repository.NewStore(context.Background(), tableName, cacheEndpoint, configPath)

	if err != nil {
		return err
	}

	// Step 4: create the S3 client and link signer for the photos bucket.
	s3Client, err := storage.NewClient(context.Background())

	if err != nil {
		return err
	}

	presigner := storage.NewPresigner(s3Client, bucket)

	// Step 5: give the repository and signer to the image handler.
	handler := api.NewImageHandler(repo, presigner)

	// Step 6: start Lambda's request loop, using handler.DownloadURL for each invocation.
	lambda.Start(handler.DownloadURL)

	return nil
}
