//go:build unit

package api

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/lambdacontext"
)

func TestRequestContextLeavesOneSecondForResponse(t *testing.T) {
	// Arrange: Lambda supplies a deadline and request ID.
	lambdaDeadline := time.Now().Add(10 * time.Second)
	parent, cancelParent := context.WithDeadline(context.Background(), lambdaDeadline)
	defer cancelParent()
	parent = lambdacontext.NewContext(parent, &lambdacontext.LambdaContext{
		AwsRequestID: "deadline-test",
	})

	// Act
	ctx, cancel := requestContext(parent)
	defer cancel()
	deadline, hasDeadline := ctx.Deadline()

	// Assert
	if !hasDeadline || !deadline.Equal(lambdaDeadline.Add(-time.Second)) {
		t.Errorf("request deadline = %v, want %v", deadline, lambdaDeadline.Add(-time.Second))
	}

	if lambdaRequestID(ctx) != "deadline-test" {
		t.Error("request context should preserve Lambda's request ID")
	}

	if ctx.Err() != nil {
		t.Fatalf("request context ended early: %v", ctx.Err())
	}

	cancel()

	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("request context error = %v, want canceled", ctx.Err())
	}

	if parent.Err() != nil {
		t.Errorf("canceling the request should not cancel Lambda's context: %v", parent.Err())
	}
}

// ---------------------------------------------------------------------

func TestRequestContextExpiresWhenLessThanOneSecondRemains(t *testing.T) {
	// Arrange: Lambda still has time, but the request's budget is already used.
	parent, cancelParent := context.WithDeadline(context.Background(), time.Now().Add(500*time.Millisecond))
	defer cancelParent()

	// Act
	ctx, cancel := requestContext(parent)
	defer cancel()

	// Assert: the request is canceled immediately, without waiting for Lambda.
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatalf("request context error = %v, want deadline exceeded", ctx.Err())
	}

	select {
	case <-ctx.Done():
	default:
		t.Error("the expired request context should already be done")
	}
}

// ---------------------------------------------------------------------

func TestRequestContextWithoutDeadlineStaysUnchanged(t *testing.T) {
	// Arrange
	parent := lambdacontext.NewContext(context.Background(), &lambdacontext.LambdaContext{
		AwsRequestID: "local-test",
	})

	// Act
	ctx, cancel := requestContext(parent)
	cancel()

	// Assert: there is no new context or timer to cancel.
	if ctx != parent {
		t.Error("a context without a deadline should be returned unchanged")
	}

	_, hasDeadline := ctx.Deadline()

	if hasDeadline {
		t.Error("a local context should not gain a deadline")
	}

	if ctx.Err() != nil {
		t.Errorf("cancel should do nothing without a deadline, got %v", ctx.Err())
	}
}
