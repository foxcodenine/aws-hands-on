package storage

import (
	"context"
	"fmt"

	"06-online_store_product_catalog_api/internal/awsconfig"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// NewClient creates an S3 client using the AWS Region and credentials.
// AWS gives Lambda temporary credentials, so no AWS keys go in the code.
func NewClient(ctx context.Context) (*s3.Client, error) {
	cfg, err := awsconfig.Load(ctx)

	if err != nil {
		return nil, fmt.Errorf("unable to load AWS config: %w", err)
	}

	return s3.NewFromConfig(cfg), nil
}
