// Package otelx provides a simple way to configure OpenTelemetry for Go applications.
// It abstracts the initialization and setup of traces, metrics, and logs exporters.
//
// Basic usage:
//
//	func main() {
//	    ctx := context.Background()
//
//	    otelx.ConfigureOpentelemetry(
//	        otelx.WithEndpoint("localhost:4317"),
//	        otelx.WithServiceName("my-service"),
//	    )
//	    defer otelx.Shutdown(ctx)
//
//	    // Your application code...
//	}
package otelx

import (
	"context"
	"os"
	"sync/atomic"

	"github.com/nsxbet/otel-go/internal"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

var (
	fallbackClient = newClient()
	atomicClient   atomic.Value
)

func activeClient() *client {
	v := atomicClient.Load()
	if v == nil {
		return fallbackClient
	}
	return v.(*client)
}

// ConfigureOpentelemetry configures OpenTelemetry with the given options.
// By default it:
//   - Creates tracer provider with OTLP exporter
//   - Creates meter provider with OTLP exporter and runtime metrics
//   - Creates logger provider with OTLP exporter
//   - Sets TraceContext + Baggage composite context propagator
//
// Use OTELGO_DISABLED env var to completely skip configuration.
func ConfigureOpentelemetry(opts ...Option) {
	if _, ok := os.LookupEnv("OTELGO_DISABLED"); ok {
		return
	}

	ctx := context.TODO()
	conf := newConfig(opts)

	if !conf.tracingEnabled && !conf.metricsEnabled && !conf.loggingEnabled {
		return
	}

	if conf.endpoint == "" && !conf.prettyPrint {
		internal.Logger.Printf("no endpoint configured and pretty print is disabled; telemetry will not be exported")
	}

	client := newClient()

	configurePropagator(conf)
	if conf.tracingEnabled {
		client.tp = configureTracing(ctx, conf)
	}
	if conf.metricsEnabled {
		client.mp = configureMetrics(ctx, conf)
	}
	if conf.loggingEnabled {
		client.lp = configureLogging(ctx, conf)
	}

	atomicClient.Store(client)
}

// Shutdown shuts down all OpenTelemetry providers.
// This should be called before the application exits.
func Shutdown(ctx context.Context) error {
	return activeClient().Shutdown(ctx)
}

// ForceFlush forces all providers to flush their buffered data.
func ForceFlush(ctx context.Context) error {
	return activeClient().ForceFlush(ctx)
}

// TracerProvider returns the configured tracer provider.
func TracerProvider() *sdktrace.TracerProvider {
	return activeClient().tp
}

// MeterProvider returns the configured meter provider.
func MeterProvider() *sdkmetric.MeterProvider {
	return activeClient().mp
}

// LoggerProvider returns the configured logger provider.
func LoggerProvider() *sdklog.LoggerProvider {
	return activeClient().lp
}

// ReportError reports an error as a span event.
// If there is no active span in the context, a dummy span is created.
func ReportError(ctx context.Context, err error, opts ...trace.EventOption) {
	activeClient().ReportError(ctx, err, opts...)
}

// ReportPanic reports a panic and flushes telemetry data.
// Use this with defer to capture panics:
//
//	defer func() {
//	    if r := recover(); r != nil {
//	        otelx.ReportPanic(ctx, r)
//	        panic(r) // re-panic after reporting
//	    }
//	}()
func ReportPanic(ctx context.Context, val any) {
	activeClient().ReportPanic(ctx, val)
}

// SetLogger sets the internal logger used by otelx.
func SetLogger(logger internal.ILogger) {
	internal.Logger = logger
}
