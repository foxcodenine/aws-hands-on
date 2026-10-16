// This file reads cache settings from AWS Parameter Store.

package settings

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// ---------------------------------------------------------------------

// ParameterStore reads parameter values from AWS.
type ParameterStore struct {
	Client *ssm.Client // AWS client used to make the requests
}

// Check at build time that ParameterStore has the Get method required by Reader.
// The build fails if the method is missing or its signature does not match.
var _ Reader = ParameterStore{}

// ---------------------------------------------------------------------

// NewClient creates a Parameter Store client using the AWS Region and credentials.
// AWS gives Lambda temporary credentials, so no AWS keys go in the code.
// Parameter Store is part of AWS Systems Manager, which the SDK calls ssm.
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

// Get reads the named parameters from AWS in one call.
// It returns a map of parameter names to their text values.
// Missing parameters are left out. A failed AWS call returns an error.
func (p ParameterStore) Get(ctx context.Context, names []string) (map[string]string, error) {

	// Step 1: prepare the parameter names to request.
	input := &ssm.GetParametersInput{Names: names}

	// Step 2: ask AWS for the values and check for failure.
	response, err := p.Client.GetParameters(ctx, input)

	if err != nil {
		return nil, fmt.Errorf("get parameters: %w", err)
	}

	// Step 3: copy the returned names and values into a map.
	// aws.ToString converts the SDK's string pointers into strings.
	values := make(map[string]string, len(response.Parameters))

	for _, parameter := range response.Parameters {
		values[aws.ToString(parameter.Name)] = aws.ToString(parameter.Value)
	}

	return values, nil
}
