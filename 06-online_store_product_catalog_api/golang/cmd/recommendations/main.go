// This program starts the HTTP server for the recommendations service.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"06-online_store_product_catalog_api/internal/api"
	"06-online_store_product_catalog_api/internal/repository"
)

func main() {
	err := run()

	if err != nil {
		slog.Error("recommendations server failed", "err", err)
		os.Exit(1)
	}
}

// ----

func run() error {
	// Step 1. Read the DynamoDB table name and HTTP port.
	tableName := os.Getenv("PRODUCTS_TABLE")
	if tableName == "" {
		return errors.New("PRODUCTS_TABLE is not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	// Step 2. Create the product repository. Empty cache settings mean DynamoDB only.
	products, err := repository.NewStore(context.Background(), tableName, "", "")

	if err != nil {
		return err
	}

	// Step 3. Give the server the router and start listening for requests.
	server := &http.Server{
		Addr:    ":" + port,
		Handler: api.NewRecommendationMux(products),
	}
	return server.ListenAndServe()
}
