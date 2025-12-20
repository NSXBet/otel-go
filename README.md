# otel-go

A simple, opinionated OpenTelemetry SDK wrapper for Go applications. Provides easy configuration for traces, metrics, and logs with sensible defaults.

## Features

- **All three signals**: Traces, metrics, and logs
- **Protocol support**: gRPC (default) and HTTP/protobuf
- **Istio compatibility**: B3 and x-request-id propagation out of the box
- **Production defaults**: Compression, retry, and intelligent batching enabled
- **Backend agnostic**: Works with any OTLP-compatible backend (Jaeger, Tempo, SigNoz, etc.)

## Installation

```bash
go get github.com/nsxbet/otel-go
```

## Quick Start

```go
package main

import (
    "context"
    "log"
    "net/http"

    "github.com/nsxbet/otel-go/otelx"
    "go.opentelemetry.io/otel"
)

func main() {
    // Configure OpenTelemetry
    otelx.ConfigureOpentelemetry(
        otelx.WithServiceName("my-service"),  // (Optional) Automatically set when running in Kubernetes
        otelx.WithServiceVersion("1.0.0"),    // (Optional) Automatically set when running in Kubernetes
        otelx.WithEndpoint("localhost:4317"), // (Optional) Automatically set when running in Kubernetes
        otelx.WithInsecure(),                 // (Optional) For local development
    )
    defer otelx.Shutdown(context.Background())

    // Use OpenTelemetry as usual
    tracer := otel.Tracer("my-service")
    ctx, span := tracer.Start(context.Background(), "my-operation")
    defer span.End()

    // Your application code...
}
```

## Configuration Options

### Endpoint Configuration

```go
// Set OTLP endpoint (or use OTEL_EXPORTER_OTLP_ENDPOINT env var)
otelx.WithEndpoint("localhost:4317")

// Use HTTP protocol instead of gRPC
otelx.WithProtocol(otelx.ProtocolHTTP)

// Allow insecure connections (no TLS)
otelx.WithInsecure()

// Custom TLS configuration
otelx.WithTLSConfig(tlsConfig)

// Custom headers (e.g., for authentication)
otelx.WithHeaders(map[string]string{
    "Authorization": "Bearer token",
})
```

### Resource Attributes

```go
// Service identification
otelx.WithServiceName("my-service")
otelx.WithServiceVersion("1.0.0")
otelx.WithDeploymentEnvironment("production")

// Additional attributes
otelx.WithResourceAttributes(
    attribute.String("team", "platform"),
    attribute.String("region", "us-east-1"),
)
```

### Signal Control

```go
// Enable metrics and logs (disabled by default)
otelx.WithMetricsEnabled(true)
otelx.WithLoggingEnabled(true)

// Disable tracing (enabled by default)
otelx.WithTracingDisabled()
```

### Tracing Options

```go
// Custom sampler
otelx.WithTraceSampler(sdktrace.AlwaysSample())

// Disable Istio/B3 propagation (use only W3C TraceContext)
otelx.WithIstioPropagation(false)

// Pretty print spans to stdout (for debugging)
otelx.WithPrettyPrintSpanExporter()

// Custom span processor
otelx.WithSpanProcessor(myProcessor)
```

### Metrics Options

```go
// Change metric export interval (default: 15s)
otelx.WithMetricReaderInterval(30 * time.Second)

// Disable runtime metrics collection
otelx.WithRuntimeMetrics(false)
```

### Export Efficiency

```go
// Disable compression (enabled by default)
otelx.WithCompression(false)

// Disable retry (enabled by default)
otelx.WithRetry(false)
```

## Environment Variables

The following environment variables are supported:

| Variable | Description |
|----------|-------------|
| `OTEL_SERVICE_NAME` | Service name (sets `service.name` resource attribute) |
| `OTEL_RESOURCE_ATTRIBUTES` | Resource attributes as `key1=value1,key2=value2` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | OTLP endpoint URL |
| `OTEL_EXPORTER_OTLP_HEADERS` | Headers as `key1=value1,key2=value2` |
| `OTEL_EXPORTER_OTLP_PROTOCOL` | Protocol: `grpc` or `http/protobuf` |
| `OTELGO_DISABLED` | Set to any value to disable telemetry |

## Graceful Shutdown

For production applications, ensure proper shutdown with context timeout:

```go
func main() {
    ctx := context.Background()

    otelx.ConfigureOpentelemetry(
        otelx.WithServiceName("my-service"),
        otelx.WithEndpoint("localhost:4317"),
    )

    // Handle shutdown gracefully
    defer func() {
        shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
        defer cancel()

        if err := otelx.Shutdown(shutdownCtx); err != nil {
            log.Printf("Error shutting down telemetry: %v", err)
        }
    }()

    // Set up signal handling for graceful shutdown
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

    // Run your application...

    <-sigCh // Wait for shutdown signal
}
```

## Error and Panic Reporting

```go
// Report an error on the current span
otelx.ReportError(ctx, err)

// Report a panic (use in defer)
defer func() {
    if r := recover(); r != nil {
        otelx.ReportPanic(ctx, r)
        panic(r) // Re-panic after reporting
    }
}()
```

## Istio Compatibility

By default, otelx propagates headers required for distributed tracing in Istio service meshes:

- `traceparent` / `tracestate` (W3C Trace Context)
- `baggage` (W3C Baggage)
- `x-b3-traceid`, `x-b3-spanid`, `x-b3-parentspanid`, `x-b3-sampled` (B3)
- `x-request-id` (Istio request correlation)

Access the request ID in your handlers:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    requestID := otelx.RequestIDFromContext(r.Context())
    // Use requestID for logging, correlation, etc.
}
```

## Default Configuration

| Setting | Default |
|---------|---------|
| Tracing | Enabled |
| Metrics | Disabled |
| Logging | Disabled |
| Protocol | gRPC |
| Compression | Enabled (gzip) |
| Retry | Enabled (exponential backoff) |
| Batch timeout | 5 seconds |
| Metric interval | 15 seconds |
| Runtime metrics | Enabled |
| Istio propagation | Enabled |

## License

Apache License 2.0 - see [LICENSE](LICENSE) for details.
