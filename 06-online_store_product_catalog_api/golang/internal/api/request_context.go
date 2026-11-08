package api

import (
	"context"
	"time"
)

// requestContext makes request work stop one second before Lambda's time runs out.
// This leaves time for the handler to return a response.
func requestContext(ctx context.Context) (context.Context, context.CancelFunc) {

	// Step 1: read the time Lambda will stop this invocation.
	// Lambda supplies this deadline in the handler's context.
	deadline, hasDeadline := ctx.Deadline()

	if !hasDeadline {
		// Local calls and tests may have no deadline. Keep their context unchanged.
		// Return a cancel function that does nothing: there is no timer to release.
		return ctx, func() {}
	}

	// Step 2: create a child context that expires one second earlier.
	return context.WithDeadline(ctx, deadline.Add(-time.Second))
}
