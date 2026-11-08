package awsconfig

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/retry"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/config"
)

// Load prepares the AWS SDK configuration shared by the service clients.
func Load(ctx context.Context) (aws.Config, error) {

	// Step 1: use one millisecond to test timeout responses in AWS.
	// Restore two seconds after this check.
	client := awshttp.NewBuildableClient()
	client = client.WithTimeout(time.Millisecond)

	// Step 2: load AWS config with this HTTP client and retry settings.
	return config.LoadDefaultConfig(ctx,

		config.WithHTTPClient(client),

		// Each client gets its own retryer and retry quota.
		config.WithRetryer(func() aws.Retryer {
			// Three attempts total, with waits of at most one second.
			return retry.NewStandard(func(options *retry.StandardOptions) {
				options.MaxAttempts = 3
				options.MaxBackoff = time.Second
			})
		}),
	)
}
