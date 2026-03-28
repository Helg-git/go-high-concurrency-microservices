package main

import (
	"math/rand"

	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/attribute"
)

// RecommendedSamplingConfig shows the recommended production sampling config.
func RecommendedSamplingConfig(exp tracesdk.SpanExporter) *tracesdk.TracerProvider {
	return tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(exp),
		tracesdk.WithSampler(tracesdk.ParentBased(
			tracesdk.TraceIDRatioBased(0.1),
		)),
	)
}

// errorAwareSampler is a custom sampler that captures all error requests.
type errorAwareSampler struct {
	ratio float64
}

func (s errorAwareSampler) ShouldSample(
	p tracesdk.SamplingParameters,
) tracesdk.SamplingResult {
	if hasErrorTag(p.Attributes) {
		return tracesdk.SamplingResult{Decision: tracesdk.RecordAndSample}
	}
	if rand.Float64() < s.ratio {
		return tracesdk.SamplingResult{Decision: tracesdk.RecordAndSample}
	}
	return tracesdk.SamplingResult{Decision: tracesdk.Drop}
}

func (s errorAwareSampler) Description() string {
	return "ErrorAwareSampler"
}

func hasErrorTag(attrs []attribute.KeyValue) bool {
	for _, attr := range attrs {
		if attr.Key == "error" {
			return true
		}
	}
	return false
}
