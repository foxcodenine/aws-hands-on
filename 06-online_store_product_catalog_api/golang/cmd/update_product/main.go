package main

import (
	"06-online_store_product_catalog_api/internal/api"
	"06-online_store_product_catalog_api/internal/db"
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
		slog.Error("startup failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// Step 1: JSON logs for CloudWatch.
	logging.Setup()

	// Step 2: which table to use. Set by Terraform; checked here so a missing
	// value fails at startup with a clear message, not on every request.
	tableName := os.Getenv("PRODUCTS_TABLE")

	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	// Step 3: the DynamoDB client, and the handler that uses it.
	client, err := db.NewClient(context.Background())

	if err != nil {
		return err
	}

	repo := repository.NewProductRepository(client, tableName)
	handler := api.NewProductHandler(repo)

	// Step 4: hand requests to the handler. This blocks for the life of the
	// execution environment, so nothing after it runs until Lambda shuts the
	// container down.
	lambda.Start(handler.Update)

	return nil
}
