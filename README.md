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
import (
    "context"

    "github.com/nsxbet/otel-go/otelx"
    "go.opentelemetry.io/otel"
)

func main() {
    otelx.ConfigureOpentelemetry()
    defer otelx.Shutdown(context.Background())

    // Use OpenTelemetry as usual
    tracer := otel.Tracer("my-service")
    _, span := tracer.Start(context.Background(), "my-operation")
    defer span.End()

    // Your application code...
}
```

Configure via environment variables or options:

```bash
export OTEL_SERVICE_NAME=my-service
export OTEL_EXPORTER_OTLP_ENDPOINT=localhost:4317
```

## Library instrumentation

### net/http Server

**Install instrumentation**

```sh
go get go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp
```

**Example**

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
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		span := trace.SpanFromContext(r.Context())
		span.SetAttributes(attribute.String("custom.key", "value"))
		fmt.Fprint(w, "Hello with tracing!")
	})

	// Wrap with otelhttp middleware
	handler := otelhttp.NewHandler(mux, "my-server")

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
```

### net/http Client

**Example** ([full example](examples/http-client/main.go))

```go
package main

import (
	"context"
	"io"
	"log"
	"net/http"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	// Create an instrumented HTTP client
	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	// Create request with context (required for trace propagation)
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "https://example.com", nil)

	// Spans are created automatically for each request
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("Response: %s", body[:100])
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

See [Redis Instrumentation Guide](docs/redis-instrumentation.md) for cluster, sentinel, pipelines, and metrics.

#### Kafka (franz-go)

**Install instrumentation**

```sh
go get github.com/twmb/franz-go/pkg/kgo
go get github.com/twmb/franz-go/plugin/kotel
```

**Example**

```go
import (
	"context"

	"github.com/nsxbet/otel-go/otelx"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
)

func main() {
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	// Setup tracing and metrics
	tracer := kotel.NewTracer(
		kotel.TracerProvider(otel.GetTracerProvider()),
		kotel.TracerPropagator(otel.GetTextMapPropagator()),
	)
	meter := kotel.NewMeter(kotel.MeterProvider(otel.GetMeterProvider()))
	kotelService := kotel.NewKotel(kotel.WithTracer(tracer), kotel.WithMeter(meter))

	// Create instrumented client
	client, _ := kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
		kgo.WithHooks(kotelService.Hooks()...),
	)
	defer client.Close()
}
```

See [Kafka Instrumentation Guide](docs/kafka-instrumentation.md) for producer, consumer, and processing span patterns.

### Runtime Metrics

**Install instrumentation**

```sh
go get go.opentelemetry.io/contrib/instrumentation/runtime
```

**Example**

```go
import (
	"context"
	"log"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/runtime"
)

func main() {
	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(context.Background())

	// Start runtime metrics collection
	if err := runtime.Start(); err != nil {
		log.Fatal(err)
	}

	// Your application code...
}
```

See [Runtime Metrics Guide](docs/runtime-metrics.md) for configuration options and collected metrics.

### AWS SDK

**Install instrumentation**

```sh
go get go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws
```

**Example**

```go
import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(ctx)

	// Load AWS configuration
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Add OpenTelemetry instrumentation
	otelaws.AppendMiddlewares(&cfg.APIOptions)

	// Create instrumented S3 client - all calls are automatically traced
	s3Client := s3.NewFromConfig(cfg)
	result, _ := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	// ...
}
```

See [AWS SDK Instrumentation Guide](docs/aws-sdk-instrumentation.md) for DynamoDB, SQS, SNS examples and service-specific attributes.

See more library instrumentation options in the [OpenTelemetry Go Instrumentation](https://opentelemetry.io/docs/languages/go/libraries/) documentation.

## Configuration

See [Configuration Options](docs/configuration.md) for all available options including:
- Endpoint and protocol settings
- Resource attributes
- Signal control (tracing, metrics, logging)
- Environment variables
- Default values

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

## License

Apache License 2.0 - see [LICENSE](LICENSE) for details.
