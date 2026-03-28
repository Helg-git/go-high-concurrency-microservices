package main

import (
	"context"
	"time"
)

// GoroutineTraceWrong demonstrates the wrong way to propagate trace in goroutines.
func GoroutineTraceWrong(ctx context.Context) {
	go func() {
		newCtx := context.Background() // trace info is lost
		ProcessOrder(newCtx)            // This Span won't be linked to the main chain
	}()
}

// GoroutineTraceRight demonstrates the correct way to propagate trace in goroutines.
func GoroutineTraceRight(ctx context.Context) {
	go func() {
		ProcessOrder(ctx) // Context contains parent Span info
	}()
	time.Sleep(1 * time.Second)
}

// LogWithTrace extracts TraceID from Context and writes it to log.
func LogWithTrace(ctx context.Context, msg string) {
	// span := trace.SpanFromContext(ctx)
	// traceID := span.SpanContext().TraceID()
	// log.Printf("[traceID=%s] %s", traceID, msg)
	_ = ctx
	_ = msg
}
