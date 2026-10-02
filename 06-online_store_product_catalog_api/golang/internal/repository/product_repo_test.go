//go:build !integration

package repository

import (
	"errors"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/smithy-go"
)

// Checks that isThrottled says yes to DynamoDB's three "busy" codes and no to
// everything else. No DynamoDB needed: a GenericAPIError is a fake AWS error
// with whatever code we give it. The SDK wraps its errors, so each one is
// wrapped here too, the way it arrives in the repository.
func TestIsThrottled(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"provisioned throughput", &smithy.GenericAPIError{Code: "ProvisionedThroughputExceededException"}, true},
		{"the SDK's own typed error", &types.ProvisionedThroughputExceededException{}, true},
		{"throttling", &smithy.GenericAPIError{Code: "ThrottlingException"}, true},
		{"request limit", &smithy.GenericAPIError{Code: "RequestLimitExceeded"}, true},
		{"other AWS error", &smithy.GenericAPIError{Code: "ResourceNotFoundException"}, false},
		{"not an AWS error", errors.New("boom"), false},
		{"no error", nil, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.err

			if err != nil {
				err = fmt.Errorf("operation error DynamoDB: GetItem: %w", err)
			}

			got := isThrottled(err)

			if got != c.want {
				t.Errorf("isThrottled = %v, want %v", got, c.want)
			}
		})
	}
}
