package testutil

import (
	"context"
	"testing"
	"time"
)

// NewTestContext creates a context with timeout for tests.
// The context is automatically cancelled when the test completes via t.Cleanup.
// Default timeout is 30 seconds, suitable for most unit and integration tests.
func NewTestContext(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	return ctx
}

// NewTestContextWithTimeout creates a context with a custom timeout for tests.
// Use this for tests that need longer execution times (e.g., integration tests).
func NewTestContextWithTimeout(t *testing.T, timeout time.Duration) context.Context {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	t.Cleanup(cancel)

	return ctx
}
