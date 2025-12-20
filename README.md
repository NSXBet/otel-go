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

## Library instrumentation

### net/http

**Install instrumentation**

```sh
go get go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp
```

**Complete example**

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	// Configure OpenTelemetry
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Extract the span created by otelhttp middleware
		span := trace.SpanFromContext(r.Context())

		// Add custom attributes to the span
		span.SetAttributes(attribute.String("custom.key", "value"))

		fmt.Fprint(w, "Hello net/http with tracing!")
	})

	// Wrap with otelhttp middleware to create spans automatically
	handler := otelhttp.NewHandler(mux, "net-http-server")

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
```

### gRPC

**Install instrumentation**

```sh
go get go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc
```

**gRPC Client**

```go
import (
	"context"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	// Create gRPC client with OpenTelemetry instrumentation
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	// All RPC calls are automatically traced
	// client := pb.NewYourServiceClient(conn)
	// resp, err := client.YourMethod(ctx, &pb.YourRequest{})
}
```

**gRPC Server**

```go
import (
	"context"
	"net"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

func main() {
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	// Create gRPC server with OpenTelemetry instrumentation
	s := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)

	// Register your gRPC services
	// pb.RegisterYourServiceServer(s, &yourServer{})

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	log.Println("gRPC server starting on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
```

### Databases & Caches

#### database/sql

**Install instrumentation**

```sh
go get go.opentelemetry.io/contrib/instrumentation/database/sql/otelsql
```

**Example**

```go
import (
	"context"

	_ "github.com/lib/pq"
	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/database/sql/otelsql"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func main() {
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	// Open an instrumented database connection
	db, err := otelsql.Open("postgres", dsn, otelsql.WithAttributes(
		attribute.String("db.system", "postgresql"),
	))
	if err != nil {
		log.Fatal(err)
	}

	// All operations are automatically traced when using context
	rows, err := db.QueryContext(ctx, "SELECT * FROM users WHERE id = $1", userID)
}
```

**Adding manual child spans**

```go
tracer := otel.Tracer("my-service")
ctx, span := tracer.Start(ctx, "fetch-user-details")
defer span.End()

span.SetAttributes(attribute.String("user.id", userID))

rows, err := db.QueryContext(ctx, "SELECT * FROM users WHERE id = $1", userID)
```

#### Redis

**Install instrumentation**

```sh
go get github.com/redis/go-redis/extra/redisotel/v9
```

**Example**

```go
import (
	"context"

	"github.com/nsxbet/otel-go/otelx"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
)

func main() {
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// Add OpenTelemetry instrumentation
	if err := redisotel.InstrumentTracing(rdb); err != nil {
		log.Fatal(err)
	}

	// All operations are automatically traced
	val, err := rdb.Get(ctx, "key").Result()
}
```

See more library instrumentation options in the [OpenTelemetry Go Instrumentation](https://opentelemetry.io/docs/languages/go/libraries/) documentation.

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
