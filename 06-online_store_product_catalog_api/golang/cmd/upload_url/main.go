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

// main is the only place that exits - everything below it returns errors.
func main() {
	err := run()

	if err != nil {
		slog.Error("startup failed", "err", err)
		os.Exit(1)
	}
}

// ---------------------------------------------------------------------

func run() error {
	// Step 1: JSON logs for CloudWatch.
	logging.Setup()

	// Step 2: which table and which bucket. Both set by Terraform; checked here
	// so a missing value fails at startup with a clear message.
	tableName := os.Getenv("PRODUCTS_TABLE")

	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	bucket := os.Getenv("PRODUCT_IMAGES_BUCKET")

	if bucket == "" {
		return errors.New("PRODUCT_IMAGES_BUCKET is not set")
	}

	// The cache's address. Not checked: empty just means no cache.
	cacheEndpoint := os.Getenv("CACHE_ENDPOINT")

	// Where the cache's settings live in Parameter Store. Not checked: empty
	// just means the defaults.
	configPath := os.Getenv("CONFIG_PATH")

	// Step 3: the products, to check the product exists (with the cache in front
	// when CACHE_ENDPOINT is set).
	repo, err := repository.NewStore(context.Background(), tableName, cacheEndpoint, configPath)

	if err != nil {
		return err
	}

	// Step 4: the presigner, to sign the upload link.
	s3Client, err := storage.NewClient(context.Background())

	if err != nil {
		return err
	}

	presigner := storage.NewPresigner(s3Client, bucket)

	// Step 5: the photo routes' handler needs both.
	handler := api.NewImageHandler(repo, presigner)

	// Step 6: hand requests to the handler. This blocks for the life of the
	// execution environment.
	lambda.Start(handler.UploadURL)

	return nil
}
