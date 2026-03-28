package main

import (
	"context"

	"go.opentelemetry.io/otel"
)

// ContextPropagation demonstrates how to use Context to propagate trace information.
func ContextPropagation(ctx context.Context) {
	tracer := otel.Tracer("order-service")
	spanCtx, span := tracer.Start(ctx, "ProcessOrder")
	defer span.End()
	_ = spanCtx
}
