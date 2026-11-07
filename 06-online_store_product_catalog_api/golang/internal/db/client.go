package db

import (
	"context"
	"fmt"

	"06-online_store_product_catalog_api/internal/awsconfig"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// NewClient creates a DynamoDB client using the AWS Region and credentials.
// AWS gives Lambda temporary credentials, so no AWS keys go in the code.
func NewClient(ctx context.Context) (*dynamodb.Client, error) {

	// Step 1: load the AWS Region and credentials.
	cfg, err := awsconfig.Load(ctx)

	if err != nil {
		return nil, fmt.Errorf("unable to load AWS config: %w", err)
	}

	// Step 2: create the DynamoDB client using those settings.
	return dynamodb.NewFromConfig(cfg), nil
}
