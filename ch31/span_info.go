package main

import (
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// SpanAttributesExample demonstrates adding attributes and events to a Span.
func SpanAttributesExample(span trace.Span) {
	span.SetAttributes(
		attribute.String("http.method", "GET"),
		attribute.String("http.url", "/api/orders"),
		attribute.Int64("http.status_code", 200),
	)
	span.AddEvent("cache_miss", trace.WithAttributes(
		attribute.String("cache.key", "order:ORD-2024-001"),
	))
}

// SpanStatusExample demonstrates setting Span status correctly.
func SpanStatusExample(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(trace.Status{
			Code:    trace.StatusCodeError,
			Message: err.Error(),
		})
		return
	}
	span.SetStatus(trace.StatusOK)
}
