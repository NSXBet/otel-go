# Redis Instrumentation

This guide covers instrumenting Redis clients with OpenTelemetry for distributed tracing and metrics.

## Installation

```sh
go get github.com/redis/go-redis/v9
go get github.com/redis/go-redis/extra/redisotel/v9
```

## Basic Setup

```go
package main

import (
	"context"
	"log"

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

	// Enable tracing instrumentation
	if err := redisotel.InstrumentTracing(rdb); err != nil {
		log.Fatal(err)
	}

	// Enable metrics instrumentation
	if err := redisotel.InstrumentMetrics(rdb); err != nil {
		log.Fatal(err)
	}

	// All operations are now automatically traced
	ctx := context.Background()
	if err := rdb.Set(ctx, "key", "value", 0).Err(); err != nil {
		log.Fatal(err)
	}

	val, err := rdb.Get(ctx, "key").Result()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("key = %s", val)
}
```

## Tracing Options

### Custom Tracer Provider

```go
import "go.opentelemetry.io/otel"

redisotel.InstrumentTracing(rdb,
	redisotel.WithTracerProvider(otel.GetTracerProvider()),
)
```

### Custom Attributes

```go
import "go.opentelemetry.io/otel/attribute"

redisotel.InstrumentTracing(rdb,
	redisotel.WithAttributes(
		attribute.String("environment", "production"),
		attribute.String("service.component", "cache"),
	),
)
```

### Disable Command Arguments in Spans

By default, command arguments are included in spans. To disable for security:

```go
redisotel.InstrumentTracing(rdb,
	redisotel.WithDBStatement(false),
)
```

## Metrics Options

### Custom Meter Provider

```go
import "go.opentelemetry.io/otel"

redisotel.InstrumentMetrics(rdb,
	redisotel.WithMeterProvider(otel.GetMeterProvider()),
)
```

## Cluster Client

```go
rdb := redis.NewClusterClient(&redis.ClusterOptions{
	Addrs: []string{
		"localhost:7000",
		"localhost:7001",
		"localhost:7002",
	},
})

if err := redisotel.InstrumentTracing(rdb); err != nil {
	log.Fatal(err)
}

if err := redisotel.InstrumentMetrics(rdb); err != nil {
	log.Fatal(err)
}
```

## Sentinel (Failover) Client

```go
rdb := redis.NewFailoverClient(&redis.FailoverOptions{
	MasterName:    "mymaster",
	SentinelAddrs: []string{"localhost:26379"},
})

if err := redisotel.InstrumentTracing(rdb); err != nil {
	log.Fatal(err)
}
```

## Ring Client

```go
rdb := redis.NewRing(&redis.RingOptions{
	Addrs: map[string]string{
		"shard1": "localhost:6379",
		"shard2": "localhost:6380",
	},
})

if err := redisotel.InstrumentTracing(rdb); err != nil {
	log.Fatal(err)
}
```

## Context Propagation

Always pass context to Redis operations for proper trace propagation:

```go
import "go.opentelemetry.io/otel"

func handleRequest(ctx context.Context, rdb *redis.Client) error {
	// Create a child span for the cache operation
	tracer := otel.Tracer("my-service")
	ctx, span := tracer.Start(ctx, "cache-lookup")
	defer span.End()

	// Pass context to Redis - span will be a child of "cache-lookup"
	val, err := rdb.Get(ctx, "user:123").Result()
	if err == redis.Nil {
		span.SetAttributes(attribute.Bool("cache.hit", false))
		return nil
	}
	if err != nil {
		return err
	}

	span.SetAttributes(
		attribute.Bool("cache.hit", true),
		attribute.Int("cache.value_size", len(val)),
	)
	return nil
}
```

## Pipeline Operations

Pipelines are automatically traced as a single span:

```go
func batchOperations(ctx context.Context, rdb *redis.Client) error {
	pipe := rdb.Pipeline()

	pipe.Set(ctx, "key1", "value1", 0)
	pipe.Set(ctx, "key2", "value2", 0)
	pipe.Get(ctx, "key1")

	// Executes all commands in a single span
	_, err := pipe.Exec(ctx)
	return err
}
```

## Transaction Operations

Transactions (MULTI/EXEC) are traced similarly:

```go
func transactionExample(ctx context.Context, rdb *redis.Client) error {
	// TxPipeline wraps commands in MULTI/EXEC
	pipe := rdb.TxPipeline()

	pipe.Incr(ctx, "counter")
	pipe.Expire(ctx, "counter", time.Hour)

	_, err := pipe.Exec(ctx)
	return err
}
```

## Pub/Sub

Pub/Sub operations are also instrumented:

```go
func pubsubExample(ctx context.Context, rdb *redis.Client) {
	pubsub := rdb.Subscribe(ctx, "mychannel")
	defer pubsub.Close()

	// Publish (traced)
	rdb.Publish(ctx, "mychannel", "hello")

	// Receive messages
	for msg := range pubsub.Channel() {
		log.Printf("Received: %s", msg.Payload)
	}
}
```

## Lua Scripts

Script execution is traced:

```go
var incrByScript = redis.NewScript(`
	local key = KEYS[1]
	local increment = ARGV[1]
	local value = redis.call("INCRBY", key, increment)
	return value
`)

func runScript(ctx context.Context, rdb *redis.Client) (int64, error) {
	// Script execution appears as a single span
	return incrByScript.Run(ctx, rdb, []string{"counter"}, 10).Int64()
}
```

## Collected Metrics

When metrics instrumentation is enabled, the following metrics are collected:

| Metric | Type | Description |
|--------|------|-------------|
| `db.client.connections.pool.max` | Gauge | Max connections in pool |
| `db.client.connections.pool.min` | Gauge | Min idle connections |
| `db.client.connections.pool.total` | Gauge | Total connections |
| `db.client.connections.pool.idle` | Gauge | Idle connections |
| `db.client.connections.pool.stale` | Counter | Stale connections removed |
| `db.client.connections.pool.timeouts` | Counter | Connection timeouts |
| `db.client.connections.pool.hits` | Counter | Pool hits |
| `db.client.connections.pool.misses` | Counter | Pool misses |

## Span Attributes

Traced spans include these attributes:

| Attribute | Description |
|-----------|-------------|
| `db.system` | Always "redis" |
| `db.statement` | Redis command (if enabled) |
| `db.redis.num_cmd` | Number of commands (for pipelines) |
| `net.peer.name` | Redis server hostname |
| `net.peer.port` | Redis server port |

## Complete Example

```go
package main

import (
	"context"
	"log"
	"time"

	"github.com/nsxbet/otel-go/otelx"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("redis-example"),
	)
	defer otelx.Shutdown(ctx)

	rdb := redis.NewClient(&redis.Options{
		Addr:         "localhost:6379",
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
	})
	defer rdb.Close()

	// Enable full instrumentation
	if err := redisotel.InstrumentTracing(rdb); err != nil {
		log.Fatal(err)
	}
	if err := redisotel.InstrumentMetrics(rdb); err != nil {
		log.Fatal(err)
	}

	// Verify connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	// Run traced operations
	if err := handleRequest(ctx, rdb); err != nil {
		log.Fatal(err)
	}
}

func handleRequest(ctx context.Context, rdb *redis.Client) error {
	tracer := otel.Tracer("redis-example")
	ctx, span := tracer.Start(ctx, "handleRequest")
	defer span.End()

	// Set values
	if err := rdb.Set(ctx, "key1", "value1", time.Minute).Err(); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}

	// Get value
	val, err := rdb.Get(ctx, "key1").Result()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return err
	}

	span.SetAttributes(attribute.String("result", val))
	log.Printf("Got value: %s", val)

	// Cleanup
	rdb.Del(ctx, "key1")

	return nil
}
```

## References

- [go-redis documentation](https://redis.uptrace.dev/)
- [redisotel package](https://pkg.go.dev/github.com/redis/go-redis/extra/redisotel/v9)
- [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/)
