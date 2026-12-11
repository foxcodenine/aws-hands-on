// This program starts the HTTP server for the recommendations service.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"06-online_store_product_catalog_api/internal/logging"
	"06-online_store_product_catalog_api/internal/recommendationapi"
	"06-online_store_product_catalog_api/internal/repository"
)

func main() {
	logging.Setup()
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
		Handler: recommendationapi.Routes(products),
	}
	return serveUntilStopped(server)
}

// ----

func serveUntilStopped(server *http.Server) error {
	// Ctrl+C sends an interrupt. ECS sends SIGTERM when it stops a task.
	stopContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Run the server in the background so we can wait for a signal or a server error.
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		return err
	case <-stopContext.Done():
	}

	slog.Info("shutting down")

	// The signal canceled stopContext. Start a fresh timer for active requests.
	shutdownContext, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	return server.Shutdown(shutdownContext)
}
