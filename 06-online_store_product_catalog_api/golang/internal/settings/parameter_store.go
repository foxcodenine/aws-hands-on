package settings

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// ParameterStore loads the cache settings from AWS.
type ParameterStore struct {
	Client *ssm.Client
}

var _ Loader = ParameterStore{}

// ---------------------------------------------------------------------

// NewClient uses the AWS Region and credentials to create a Parameter Store client.
// The SDK calls this service ssm, short for Systems Manager.
func NewClient(ctx context.Context) (*ssm.Client, error) {

	// Step 1: load the AWS Region and credentials.
	cfg, err := config.LoadDefaultConfig(ctx)

	if err != nil {
		return nil, fmt.Errorf("unable to load AWS config: %w", err)
	}

	// Step 2: create the Parameter Store client using those settings.
	return ssm.NewFromConfig(cfg), nil
}

// ---------------------------------------------------------------------

// Load reads both parameters and converts their text into Settings.
// Missing or invalid values use defaults. A failed call returns defaults and an error.
func (p ParameterStore) Load(ctx context.Context, path string) (Settings, error) {

	// Step 1: use CONFIG_PATH to build the two parameter names.
	enabledName := path + "/cache/enabled"
	ttlName := path + "/cache/product-ttl-seconds"
	input := &ssm.GetParametersInput{Names: []string{enabledName, ttlName}}

	// Step 2: ask AWS for the values and check for failure.
	response, err := p.Client.GetParameters(ctx, input)

	if err != nil {
		return Defaults, fmt.Errorf("get parameters: %w", err)
	}

	// Step 3: start with defaults, then apply each returned value by name.
	result := Defaults

	for _, parameter := range response.Parameters {
		name := aws.ToString(parameter.Name)
		value := aws.ToString(parameter.Value)

		switch name {
		case enabledName:
			result.CacheOn = parseCacheOn(value)
		case ttlName:
			result.ProductTTL = parseProductTTL(value)
		}
	}

	return result, nil
}
