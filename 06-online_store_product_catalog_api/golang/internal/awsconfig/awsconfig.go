package awsconfig

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/config"
)

// Load prepares the AWS SDK configuration shared by the service clients.
func Load(ctx context.Context) (aws.Config, error) {
	// Each client gets its own retryer and retry quota.
	return config.LoadDefaultConfig(ctx,
		config.WithRetryer(func() aws.Retryer {
			return retry.NewStandard(func(options *retry.StandardOptions) {
				options.MaxAttempts = 3
				options.MaxBackoff = time.Second
			})
		}),
	)
}
