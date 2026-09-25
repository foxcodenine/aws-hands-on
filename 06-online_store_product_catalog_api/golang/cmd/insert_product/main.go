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
	logging.Setup()

	// Set by Terraform. Checked here so a missing value fails at startup, with a
	// clear message, rather than on every request.
	tableName := os.Getenv("PRODUCTS_TABLE")
	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	client, err := db.NewClient(context.Background())
	if err != nil {
		return err
	}

	handler := api.NewProductHandler(repository.NewProductRepository(client, tableName))

	// Blocks for the life of the execution environment, so nothing after this
	// line runs until Lambda shuts the container down.
	lambda.Start(handler.Insert)

	return nil
}
