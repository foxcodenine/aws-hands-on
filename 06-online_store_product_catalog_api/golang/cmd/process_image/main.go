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

	// Step 2: which table to use. Set by Terraform. No bucket name is needed:
	// each S3 event already says which photo landed.
	tableName := os.Getenv("PRODUCTS_TABLE")

	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	// The cache's address. Not checked: empty just means no cache.
	cacheEndpoint := os.Getenv("CACHE_ENDPOINT")

	// Where the cache's settings live in Parameter Store. Not checked: empty
	// just means the defaults.
	configPath := os.Getenv("CONFIG_PATH")

	// Step 3: the products store (with the cache in front when
	// CACHE_ENDPOINT is set), and the handler that uses it.
	repo, err := repository.NewStore(context.Background(), tableName, cacheEndpoint, configPath)

	if err != nil {
		return err
	}

	handler := api.NewProductHandler(repo)

	// Step 4: hand S3's events to the handler. Lambda calls ProcessImage once
	// per event, each time a photo lands.
	lambda.Start(handler.ProcessImage)

	return nil
}
