// Package main demonstrates basic usage of the otelx package.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/otel"
)

func main() {
	ctx := context.Background()

	// Configure OpenTelemetry with otelx.
	// For local development, use WithPrettyPrintSpanExporter() to see spans in stdout.
	// For production, configure the endpoint to your OTLP collector.
	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("example-service"),
		otelx.WithServiceVersion("1.0.0"),
		otelx.WithDeploymentEnvironment("development"),
		// Uncomment to export to an OTLP collector:
		// otelx.WithEndpoint("localhost:4317"),
		// otelx.WithInsecure(),
		// For debugging, print spans to stdout:
		otelx.WithPrettyPrintSpanExporter(),
		// Disable metrics and logs for this simple example:
		otelx.WithMetricsDisabled(),
		otelx.WithLoggingDisabled(),
	)
	defer func() {
		if err := otelx.Shutdown(ctx); err != nil {
			fmt.Printf("Error shutting down: %v\n", err)
		}
	}()

	// Get a tracer from the global tracer provider
	tracer := otel.Tracer("example")

	// Create a span
	ctx, span := tracer.Start(ctx, "main")
	defer span.End()

	// Do some work
	doWork(ctx)

	fmt.Println("Done!")
}

func doWork(ctx context.Context) {
	tracer := otel.Tracer("example")

	ctx, span := tracer.Start(ctx, "doWork")
	defer span.End()

	// Simulate some work
	time.Sleep(100 * time.Millisecond)

	// Nested work
	doNestedWork(ctx)
}

func doNestedWork(ctx context.Context) {
	tracer := otel.Tracer("example")

	_, span := tracer.Start(ctx, "doNestedWork")
	defer span.End()

	// Simulate some work
	time.Sleep(50 * time.Millisecond)
}
