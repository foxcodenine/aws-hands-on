//go:build unit

package awsconfig

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws/retry"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
)

func TestLoadConfiguration(t *testing.T) {
	// Arrange: use local values and keep the machine's AWS files out of this test.
	directory := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(directory, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(directory, "credentials"))
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_DEFAULT_PROFILE", "")
	t.Setenv("AWS_REGION", "eu-west-1")
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_RETRY_MODE", "adaptive")
	t.Setenv("AWS_MAX_ATTEMPTS", "7")

	// Act
	cfg, err := Load(context.Background())

	// Assert: the application chooses standard retries even with other env settings.
	if err != nil {
		t.Fatalf("load AWS config: %v", err)
	}

	client, ok := cfg.HTTPClient.(*awshttp.BuildableClient)

	if !ok {
		t.Fatalf("HTTP client type = %T, want *awshttp.BuildableClient", cfg.HTTPClient)
	}

	// Temporary for the deployed timeout check; restore two seconds afterward.
	if client.GetTimeout() != time.Millisecond {
		t.Errorf("HTTP timeout = %v, want one millisecond for the deployed timeout check", client.GetTimeout())
	}

	if cfg.Retryer == nil {
		t.Fatal("expected an explicit retryer")
	}

	retryer := cfg.Retryer()
	_, standard := retryer.(*retry.Standard)

	if !standard {
		t.Fatalf("retryer type = %T, want *retry.Standard", retryer)
	}

	if retryer.MaxAttempts() != 3 {
		t.Errorf("max attempts = %d, want 3 including the first call", retryer.MaxAttempts())
	}

	for attempt := 1; attempt < 3; attempt++ {
		delay, err := retryer.RetryDelay(attempt, nil)

		if err != nil {
			t.Fatalf("retry delay for attempt %d: %v", attempt, err)
		}

		if delay < 0 || delay > time.Second {
			t.Errorf("retry delay = %v, want between zero and one second", delay)
		}
	}

	if retryer == cfg.Retryer() {
		t.Error("each client should get its own retryer")
	}
}
