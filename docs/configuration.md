# Configuration Options

## Endpoint Configuration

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

## Resource Attributes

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

## Signal Control

```go
// Enable metrics and logs (disabled by default)
otelx.WithMetricsEnabled(true)
otelx.WithLoggingEnabled(true)

// Disable tracing (enabled by default)
otelx.WithTracingDisabled()
```

## Tracing Options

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

## Metrics Options

```go
// Change metric export interval (default: 15s)
otelx.WithMetricReaderInterval(30 * time.Second)

// Disable runtime metrics collection
otelx.WithRuntimeMetrics(false)
```

## Export Efficiency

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
