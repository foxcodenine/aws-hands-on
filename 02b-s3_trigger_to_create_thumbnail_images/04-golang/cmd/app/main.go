package main

import (
	"aws-hands-on/02b-thumbnail/internal/handlers"
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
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
	cfg, err := config.LoadDefaultConfig(context.Background())

	if err != nil {
		return err
	}

	client := s3.NewFromConfig(cfg)
	handler := handlers.NewThumbnailHandler(client)

	// Blocks for the life of the execution environment, so nothing after this
	// line runs until Lambda shuts the container down.
	lambda.Start(handler.Handle)

	return nil
}
