package settings

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"06-online_store_product_catalog_api/internal/awsconfig"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// Product cache lifetime limits, in seconds: one minute to one day.
const (
	minTTLSeconds = 60
	maxTTLSeconds = 86400
)

// ---------------------------------------------------------------------

// NewClient creates a Parameter Store client using the AWS Region and credentials.
// The SDK calls this service ssm, short for Systems Manager.
func NewClient(ctx context.Context) (*ssm.Client, error) {
	// Step 1: load the AWS Region and credentials.
	cfg, err := awsconfig.Load(ctx)

	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}

	// Step 2: create the client. No parameters are read yet.
	return ssm.NewFromConfig(cfg), nil
}

// ---------------------------------------------------------------------

// Load reads both cache parameters once and returns their Go values.
// Missing or invalid values use defaults. An AWS failure also returns an error.
func Load(ctx context.Context, client *ssm.Client, path string) (Settings, error) {

	// Step 1: build both parameter names from the supplied path.
	enabledName := path + "/cache/enabled"
	ttlName := path + "/cache/product-ttl-seconds"

	input := &ssm.GetParametersInput{
		Names: []string{enabledName, ttlName},
	}

	// Step 2: ask Parameter Store for both values in one call.
	response, err := client.GetParameters(ctx, input)

	if err != nil {
		return Defaults(), fmt.Errorf("load cache settings: %w", err)
	}

	// Step 3: start with defaults, then apply the returned values by name.
	values := Defaults()

	for _, parameter := range response.Parameters {
		name := aws.ToString(parameter.Name)
		text := strings.TrimSpace(aws.ToString(parameter.Value))

		switch name {
		case enabledName:
			enabled, err := strconv.ParseBool(text)

			if err != nil {
				continue // Keep the default for this parameter.
			}

			values.CacheEnabled = enabled

		case ttlName:
			seconds, err := strconv.Atoi(text)

			if err != nil {
				continue // Keep the default for this parameter.
			}

			// Apply limits before converting to a duration to avoid overflow.
			if seconds < minTTLSeconds {
				seconds = minTTLSeconds
			}

			if seconds > maxTTLSeconds {
				seconds = maxTTLSeconds
			}

			values.ProductTTL = time.Duration(seconds) * time.Second
		}
	}

	return values, nil
}
