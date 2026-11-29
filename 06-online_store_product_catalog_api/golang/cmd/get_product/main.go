package main

import (
	"06-online_store_product_catalog_api/internal/activity"
	"06-online_store_product_catalog_api/internal/api"
	"06-online_store_product_catalog_api/internal/awsconfig"
	"06-online_store_product_catalog_api/internal/logging"
	"06-online_store_product_catalog_api/internal/repository"
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/service/firehose"
)

// main starts the get-product Lambda.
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
	// A missing table name stops startup with a clear error.
	tableName := os.Getenv("PRODUCTS_TABLE")

	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	// Optional: the Valkey cache address. Empty means DynamoDB only.
	cacheEndpoint := os.Getenv("CACHE_ENDPOINT")

	// Optional: the cache settings path in Parameter Store.
	// Empty uses defaults without reading Parameter Store.
	configPath := os.Getenv("CONFIG_PATH")

	// Optional: an empty stream name leaves product-view sending disabled.
	activityStream := os.Getenv("ACTIVITY_STREAM")

	// Step 3: create the product repository, with a cache if available.
	ctx := context.Background()
	repo, err := repository.NewStore(ctx, tableName, cacheEndpoint, configPath)

	if err != nil {
		return err
	}

	// Step 4: give the repository to the product handler.
	handler := api.NewProductHandler(repo)

	// Step 5: create one Firehose sender to reuse across requests.
	if activityStream != "" {
		cfg, err := awsconfig.Load(ctx)

		if err != nil {
			slog.Warn("activity sender setup failed, running without it", "err", err)
		} else {
			client := firehose.NewFromConfig(cfg)
			handler.ActivitySender = activity.NewFirehoseSender(client, activityStream)
		}
	}

	// Step 6: start Lambda's request loop, using handler.Get for each invocation.
	lambda.Start(handler.Get)

	return nil
}
