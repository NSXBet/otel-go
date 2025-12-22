# Kafka Instrumentation (franz-go)

This guide covers instrumenting Kafka clients using [franz-go](https://github.com/twmb/franz-go) with OpenTelemetry for distributed tracing and metrics via the [kotel](https://github.com/twmb/franz-go/tree/master/plugin/kotel) plugin.

## Installation

```sh
go get github.com/twmb/franz-go/pkg/kgo
go get github.com/twmb/franz-go/plugin/kotel
```

## Basic Setup

```go
package main

import (
	"context"
	"log"

	"github.com/nsxbet/otel-go/otelx"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("kafka-example"),
	)
	defer otelx.Shutdown(ctx)

	// Create kotel tracer
	tracer := kotel.NewTracer(
		kotel.TracerProvider(otel.GetTracerProvider()),
		kotel.TracerPropagator(otel.GetTextMapPropagator()),
	)

	// Create kotel meter
	meter := kotel.NewMeter(
		kotel.MeterProvider(otel.GetMeterProvider()),
	)

	// Create kotel service with tracer and meter
	kotelService := kotel.NewKotel(
		kotel.WithTracer(tracer),
		kotel.WithMeter(meter),
	)

	// Create Kafka client with instrumentation hooks
	client, err := kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
		kgo.WithHooks(kotelService.Hooks()...),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Use client...
}
```

## Producer Example

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/nsxbet/otel-go/otelx"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("kafka-producer"),
	)
	defer otelx.Shutdown(ctx)

	// Setup instrumentation
	tracer := kotel.NewTracer(
		kotel.TracerProvider(otel.GetTracerProvider()),
		kotel.TracerPropagator(otel.GetTextMapPropagator()),
		kotel.ClientID("my-producer"),
	)
	meter := kotel.NewMeter(
		kotel.MeterProvider(otel.GetMeterProvider()),
	)
	kotelService := kotel.NewKotel(
		kotel.WithTracer(tracer),
		kotel.WithMeter(meter),
	)

	client, err := kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
		kgo.WithHooks(kotelService.Hooks()...),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Produce a record - spans are created automatically
	record := &kgo.Record{
		Topic: "my-topic",
		Key:   []byte("key"),
		Value: []byte("hello world"),
	}

	// Pass context for trace propagation
	client.Produce(ctx, record, func(r *kgo.Record, err error) {
		if err != nil {
			log.Printf("Failed to produce: %v", err)
			return
		}
		fmt.Printf("Produced to partition %d at offset %d\n",
			r.Partition, r.Offset)
	})

	// Flush to ensure delivery
	if err := client.Flush(ctx); err != nil {
		log.Fatal(err)
	}
}
```

## Consumer Example

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/nsxbet/otel-go/otelx"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("kafka-consumer"),
	)
	defer otelx.Shutdown(context.Background())

	// Setup instrumentation with consumer group
	tracer := kotel.NewTracer(
		kotel.TracerProvider(otel.GetTracerProvider()),
		kotel.TracerPropagator(otel.GetTextMapPropagator()),
		kotel.ClientID("my-consumer"),
		kotel.ConsumerGroup("my-group"),
	)
	meter := kotel.NewMeter(
		kotel.MeterProvider(otel.GetMeterProvider()),
	)
	kotelService := kotel.NewKotel(
		kotel.WithTracer(tracer),
		kotel.WithMeter(meter),
	)

	client, err := kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
		kgo.ConsumerGroup("my-group"),
		kgo.ConsumeTopics("my-topic"),
		kgo.WithHooks(kotelService.Hooks()...),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Consume messages
	for {
		fetches := client.PollFetches(ctx)
		if ctx.Err() != nil {
			break
		}

		fetches.EachError(func(t string, p int32, err error) {
			log.Printf("Fetch error topic %s partition %d: %v", t, p, err)
		})

		fetches.EachRecord(func(record *kgo.Record) {
			// Create a processing span for each record
			processCtx, span := tracer.WithProcessSpan(record)

			// Process the message
			if err := processMessage(processCtx, record); err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			}

			span.End()
		})
	}
}

func processMessage(ctx context.Context, record *kgo.Record) error {
	fmt.Printf("Received: topic=%s partition=%d offset=%d key=%s value=%s\n",
		record.Topic, record.Partition, record.Offset,
		string(record.Key), string(record.Value))
	return nil
}
```

## Tracer Options

### TracerProvider

Use a custom tracer provider:

```go
kotel.NewTracer(
	kotel.TracerProvider(otel.GetTracerProvider()),
)
```

### TracerPropagator

Configure context propagation (required for distributed tracing):

```go
kotel.NewTracer(
	kotel.TracerPropagator(otel.GetTextMapPropagator()),
)
```

### ClientID

Add client identifier to span attributes:

```go
kotel.NewTracer(
	kotel.ClientID("order-service-producer"),
)
```

### ConsumerGroup

Include consumer group in span attributes:

```go
kotel.NewTracer(
	kotel.ConsumerGroup("order-processors"),
)
```

### KeyFormatter

Custom function to format record keys in spans:

```go
kotel.NewTracer(
	kotel.KeyFormatter(func(r *kgo.Record) string {
		// Custom key formatting logic
		return fmt.Sprintf("key:%s", string(r.Key))
	}),
)
```

### LinkSpans

Create linked spans instead of parent-child relationships:

```go
kotel.NewTracer(
	kotel.LinkSpans(),
)
```

## Meter Options

### MeterProvider

Use a custom meter provider:

```go
kotel.NewMeter(
	kotel.MeterProvider(otel.GetMeterProvider()),
)
```

### WithMergedConnectsMeter

Merge connection success/failure into a single metric with outcome attribute:

```go
kotel.NewMeter(
	kotel.MeterProvider(otel.GetMeterProvider()),
	kotel.WithMergedConnectsMeter(),
)
```

## Span Types

Kotel creates three types of spans:

| Span | Created | Description |
|------|---------|-------------|
| `publish` | Automatic | When a record is produced |
| `receive` | Automatic | When a record is fetched |
| `process` | Manual | Call `tracer.WithProcessSpan(record)` |

### Processing Span Pattern

Always create a processing span when consuming:

```go
fetches.EachRecord(func(record *kgo.Record) {
	// Creates span linked to producer's trace
	ctx, span := tracer.WithProcessSpan(record)
	defer span.End()

	// Your processing logic with traced context
	if err := handleRecord(ctx, record); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
})
```

## Collected Metrics

### Connection Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `messaging.kafka.connects.count` | Counter | Successful connections per broker |
| `messaging.kafka.connect_errors.count` | Counter | Failed connections per broker |
| `messaging.kafka.disconnects.count` | Counter | Disconnections per broker |

### Network I/O Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `messaging.kafka.write_bytes` | Counter | Bytes written per broker |
| `messaging.kafka.write_errors.count` | Counter | Write errors per broker |
| `messaging.kafka.read_bytes.count` | Counter | Bytes read per broker |
| `messaging.kafka.read_errors.count` | Counter | Read errors per broker |

### Kafka Operation Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `messaging.kafka.produce_bytes.count` | Counter | Bytes produced per broker/topic |
| `messaging.kafka.produce_records.count` | Counter | Records produced per broker/topic |
| `messaging.kafka.fetch_bytes.count` | Counter | Bytes fetched per broker/topic |
| `messaging.kafka.fetch_records.count` | Counter | Records fetched per broker/topic |

### Metric Attributes

- `node_id`: Kafka broker node ID
- `topic`: Kafka topic name

## HTTP to Kafka Trace Propagation

Propagate traces from HTTP handlers to Kafka:

```go
func handleOrder(w http.ResponseWriter, r *http.Request) {
	// HTTP span is the parent
	ctx := r.Context()

	// Create order event
	record := &kgo.Record{
		Topic: "orders",
		Key:   []byte(orderID),
		Value: orderJSON,
	}

	// Pass HTTP context - trace is propagated to Kafka
	kafkaClient.Produce(ctx, record, func(r *kgo.Record, err error) {
		if err != nil {
			log.Printf("Failed to produce order event: %v", err)
		}
	})

	w.WriteHeader(http.StatusAccepted)
}
```

## Complete Example

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/nsxbet/otel-go/otelx"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("kafka-demo"),
	)
	defer otelx.Shutdown(context.Background())

	// Full instrumentation setup
	tracer := kotel.NewTracer(
		kotel.TracerProvider(otel.GetTracerProvider()),
		kotel.TracerPropagator(otel.GetTextMapPropagator()),
		kotel.ClientID("kafka-demo"),
		kotel.ConsumerGroup("demo-group"),
	)

	meter := kotel.NewMeter(
		kotel.MeterProvider(otel.GetMeterProvider()),
		kotel.WithMergedConnectsMeter(),
	)

	kotelService := kotel.NewKotel(
		kotel.WithTracer(tracer),
		kotel.WithMeter(meter),
	)

	// Create client
	client, err := kgo.NewClient(
		kgo.SeedBrokers("localhost:9092"),
		kgo.ConsumerGroup("demo-group"),
		kgo.ConsumeTopics("demo-topic"),
		kgo.WithHooks(kotelService.Hooks()...),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Start producer goroutine
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				produceMessage(ctx, client)
			}
		}
	}()

	// Consume messages
	for {
		fetches := client.PollFetches(ctx)
		if ctx.Err() != nil {
			break
		}

		fetches.EachError(func(t string, p int32, err error) {
			log.Printf("Fetch error: %v", err)
		})

		fetches.EachRecord(func(record *kgo.Record) {
			processCtx, span := tracer.WithProcessSpan(record)
			defer span.End()

			span.SetAttributes(
				attribute.String("message.key", string(record.Key)),
			)

			if err := processRecord(processCtx, record); err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			}
		})
	}
}

func produceMessage(ctx context.Context, client *kgo.Client) {
	appTracer := otel.Tracer("kafka-demo")
	ctx, span := appTracer.Start(ctx, "send-message")
	defer span.End()

	record := &kgo.Record{
		Topic: "demo-topic",
		Key:   []byte(fmt.Sprintf("key-%d", time.Now().Unix())),
		Value: []byte(fmt.Sprintf("message at %s", time.Now().Format(time.RFC3339))),
	}

	client.Produce(ctx, record, func(r *kgo.Record, err error) {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return
		}
		span.SetAttributes(
			attribute.Int64("kafka.partition", int64(r.Partition)),
			attribute.Int64("kafka.offset", r.Offset),
		)
	})
}

func processRecord(ctx context.Context, record *kgo.Record) error {
	fmt.Printf("Processing: key=%s value=%s\n",
		string(record.Key), string(record.Value))
	return nil
}
```

## References

- [franz-go documentation](https://github.com/twmb/franz-go)
- [kotel plugin](https://github.com/twmb/franz-go/tree/master/plugin/kotel)
- [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/)
