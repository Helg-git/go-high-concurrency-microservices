package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("order-service")

// CreateOrderHandler handles order creation requests with tracing.
func CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "CreateOrder")
	defer span.End()

	span.SetAttributes(
		attribute.String("order.id", "ORD-2024-001"),
		attribute.String("user.id", "U-10086"),
	)

	orderID := ProcessOrder(ctx)
	err := ProcessPayment(ctx, orderID)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(trace.Status{
			Code:    trace.StatusCodeError,
			Message: err.Error(),
		})
		http.Error(w, "payment failed", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Order %s created successfully", orderID)
}

// ProcessOrder processes the order (child Span).
func ProcessOrder(ctx context.Context) string {
	_, span := tracer.Start(ctx, "ProcessOrder")
	defer span.End()
	_ = ctx
	time.Sleep(100 * time.Millisecond)
	return "ORD-2024-001"
}

// ProcessPayment processes the payment (child Span).
func ProcessPayment(ctx context.Context, orderID string) error {
	_, span := tracer.Start(ctx, "ProcessPayment")
	defer span.End()
	_ = ctx
	span.SetAttributes(attribute.String("order.id", orderID))
	time.Sleep(200 * time.Millisecond)
	return nil
}
