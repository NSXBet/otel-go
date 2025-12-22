# Go Runtime Metrics Instrumentation

This guide covers instrumenting Go runtime metrics with OpenTelemetry using the [runtime instrumentation package](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/runtime).

## Installation

```sh
go get go.opentelemetry.io/contrib/instrumentation/runtime
```

## Basic Setup

```go
package main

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

## Configuration Options

### WithMeterProvider

Use a custom meter provider instead of the global one:

```go
import "go.opentelemetry.io/otel"

runtime.Start(
	runtime.WithMeterProvider(otel.GetMeterProvider()),
)
```

### WithMinimumReadMemStatsInterval

Set the minimum interval between `runtime.ReadMemStats()` calls. This is an expensive operation, so throttling is recommended:

```go
import "time"

runtime.Start(
	runtime.WithMinimumReadMemStatsInterval(15 * time.Second),
)
```

**Default**: 15 seconds

## Collected Metrics

The runtime instrumentation collects the following metrics:

| Metric | Unit | Description |
|--------|------|-------------|
| `go.memory.used` | By | Memory used by the Go runtime |
| `go.memory.limit` | By | Go runtime memory limit (if configured via `GOMEMLIMIT`) |
| `go.memory.allocated` | By | Memory allocated to the heap |
| `go.memory.allocations` | {allocation} | Count of heap allocations |
| `go.memory.gc.goal` | By | Heap size target for end of GC cycle |
| `go.goroutine.count` | {goroutine} | Count of live goroutines |
| `go.processor.limit` | {thread} | Number of OS threads for user-level Go code (`GOMAXPROCS`) |
| `go.config.gogc` | % | Heap size target percentage (`GOGC`, default: 100) |

## Advanced: Schedule Duration Histogram

For precomputed histogram metrics showing goroutine scheduling latency, use the `Producer` API:

```go
import (
	"go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel/sdk/metric"
)

// Create a reader with the runtime producer
reader := metric.NewPeriodicReader(
	exporter,
	metric.WithProducer(runtime.NewProducer()),
)
```

This adds the `go.schedule.duration` metric showing how long goroutines spent in the scheduler's runnable state before running.

## Complete Example

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/contrib/instrumentation/runtime"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("my-service"),
	)
	defer otelx.Shutdown(ctx)

	// Start runtime metrics collection
	if err := runtime.Start(
		runtime.WithMinimumReadMemStatsInterval(15 * time.Second),
	); err != nil {
		log.Fatalf("Failed to start runtime metrics: %v", err)
	}
	log.Println("Runtime metrics collection started")

	// Set up HTTP server with instrumentation
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	handler := otelhttp.NewHandler(mux, "my-server")
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	// Start server in goroutine
	go func() {
		log.Println("Server starting on :8080")
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
	log.Println("Server stopped")
}
```

## Viewing Metrics

Once runtime metrics are being collected, you can view them in your OTLP-compatible backend (Jaeger, Tempo, SigNoz, Grafana, etc.):

1. **Memory Usage**: Monitor `go.memory.used` and `go.memory.allocated` for memory consumption trends
2. **GC Behavior**: Track `go.memory.gc.goal` to understand garbage collection targets
3. **Concurrency**: Use `go.goroutine.count` to monitor goroutine leaks or spikes
4. **Performance**: Check `go.processor.limit` to verify your `GOMAXPROCS` setting

## Best Practices

1. **Always enable runtime metrics in production** - They provide essential visibility into Go runtime behavior with minimal overhead

2. **Use appropriate read intervals** - The default 15-second interval balances accuracy with performance. Only decrease if you need higher resolution

3. **Combine with application metrics** - Runtime metrics complement your custom application metrics for comprehensive observability

4. **Set resource limits** - Configure `GOMEMLIMIT` and `GOMAXPROCS` to make limit-related metrics meaningful

## References

- [OpenTelemetry Runtime Instrumentation](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/runtime)
- [GitHub Repository](https://github.com/open-telemetry/opentelemetry-go-contrib/tree/main/instrumentation/runtime)
- [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/)
