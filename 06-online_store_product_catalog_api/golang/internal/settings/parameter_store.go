// parameter_store.go holds the code that talks to AWS Parameter Store: it
// sends the two settings' names and gets their values back, as text.

package settings

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// ---------------------------------------------------------------------

// NewClient creates a Parameter Store client, the same way db.NewClient
// creates the DynamoDB one: inside Lambda, the Region and the credentials
// (from the function's role) come from the environment.
//
// Parameter Store is part of AWS Systems Manager, which the SDK calls ssm.
func NewClient(ctx context.Context) (*ssm.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx)

	if err != nil {
		return nil, fmt.Errorf("unable to load AWS config: %w", err)
	}

	return ssm.NewFromConfig(cfg), nil
}

// ---------------------------------------------------------------------

// ParameterStore is the real Reader: it asks AWS Parameter Store.
type ParameterStore struct {
	Client *ssm.Client
}

// This line only checks, when the code compiles, that ParameterStore has
// Reader's method.
var _ Reader = ParameterStore{}

// ---------------------------------------------------------------------

// Get reads several parameters in one GetParameters call. A name that doesn't
// exist isn't an error: Parameter Store lists it under InvalidParameters, and
// it's simply not in the map.
func (p ParameterStore) Get(ctx context.Context, names []string) (map[string]string, error) {
	input := &ssm.GetParametersInput{Names: names}

	out, err := p.Client.GetParameters(ctx, input)

	if err != nil {
		return nil, fmt.Errorf("get parameters: %w", err)
	}

	values := make(map[string]string, len(out.Parameters))

	for _, parameter := range out.Parameters {
		values[aws.ToString(parameter.Name)] = aws.ToString(parameter.Value)
	}

	return values, nil
}
