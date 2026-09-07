package observability

import (
	"context"
	"testing"
)

func TestTracingWithoutEndpointUsesNoopProvider(t *testing.T) {
	tracing, err := NewTracing(context.Background(), "", "relay-test")
	if err != nil {
		t.Fatal(err)
	}
	ctx, span := tracing.Start(context.Background(), "test-span")
	if ctx == nil || span == nil {
		t.Fatal("expected a usable no-op span")
	}
	span.End()
	if err := tracing.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}
