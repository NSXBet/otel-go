# AWS SDK Instrumentation

This guide covers instrumenting AWS SDK v2 for Go with OpenTelemetry using the [otelaws](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws) package.

## Installation

```sh
go get go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws
```

## Basic Setup

```go
package main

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

	// Create instrumented S3 client
	s3Client := s3.NewFromConfig(cfg)

	// All AWS API calls are now automatically traced
	result, err := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		log.Fatal(err)
	}

	for _, bucket := range result.Buckets {
		log.Printf("Bucket: %s", *bucket.Name)
	}
}
```

## Configuration Options

### WithTracerProvider

Use a custom tracer provider instead of the global one:

```go
import "go.opentelemetry.io/otel"

otelaws.AppendMiddlewares(
	&cfg.APIOptions,
	otelaws.WithTracerProvider(otel.GetTracerProvider()),
)
```

### WithTextMapPropagator

Use a custom propagator for context propagation:

```go
import "go.opentelemetry.io/otel"

otelaws.AppendMiddlewares(
	&cfg.APIOptions,
	otelaws.WithTextMapPropagator(otel.GetTextMapPropagator()),
)
```

### WithAttributeBuilder

Use service-specific attribute builders for richer span attributes:

```go
otelaws.AppendMiddlewares(
	&cfg.APIOptions,
	otelaws.WithAttributeBuilder(otelaws.DynamoDBAttributeBuilder),
)
```

## Service-Specific Instrumentation

### DynamoDB

```go
package main

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(ctx)

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Add DynamoDB-specific attribute builder
	otelaws.AppendMiddlewares(
		&cfg.APIOptions,
		otelaws.WithAttributeBuilder(otelaws.DynamoDBAttributeBuilder),
	)

	client := dynamodb.NewFromConfig(cfg)

	// List tables - automatically traced with DynamoDB attributes
	result, err := client.ListTables(ctx, &dynamodb.ListTablesInput{
		Limit: aws.Int32(5),
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, tableName := range result.TableNames {
		log.Printf("Table: %s", tableName)
	}
}
```

### SQS

```go
package main

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(ctx)

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Add SQS-specific attribute builder
	otelaws.AppendMiddlewares(
		&cfg.APIOptions,
		otelaws.WithAttributeBuilder(otelaws.SQSAttributeBuilder),
	)

	client := sqs.NewFromConfig(cfg)

	// Send message - automatically traced with SQS attributes
	_, err = client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String("https://sqs.us-east-1.amazonaws.com/123456789/my-queue"),
		MessageBody: aws.String("Hello from traced application"),
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

### SNS

```go
package main

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(ctx)

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Add SNS-specific attribute builder
	otelaws.AppendMiddlewares(
		&cfg.APIOptions,
		otelaws.WithAttributeBuilder(otelaws.SNSAttributeBuilder),
	)

	client := sns.NewFromConfig(cfg)

	// Publish message - automatically traced with SNS attributes
	_, err = client.Publish(ctx, &sns.PublishInput{
		TopicArn: aws.String("arn:aws:sns:us-east-1:123456789:my-topic"),
		Message:  aws.String("Hello from traced application"),
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

## Per-Client Instrumentation

You can apply instrumentation to specific clients instead of globally:

```go
package main

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry()
	defer otelx.Shutdown(ctx)

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// S3 client with default attributes
	s3Options := []func(*s3.Options){}
	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		otelaws.AppendMiddlewares(&o.APIOptions)
	})

	// DynamoDB client with service-specific attributes
	dynamoClient := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		otelaws.AppendMiddlewares(
			&o.APIOptions,
			otelaws.WithAttributeBuilder(otelaws.DynamoDBAttributeBuilder),
		)
	})

	// Use clients...
	_, _ = s3Client, dynamoClient
}
```

## Span Attributes

### Common Attributes

All AWS spans include these attributes:

| Attribute | Description |
|-----------|-------------|
| `rpc.system` | Always `aws-api` |
| `rpc.service` | AWS service name (e.g., `S3`, `DynamoDB`) |
| `rpc.method` | Operation name (e.g., `ListBuckets`, `GetItem`) |
| `aws.region` | AWS region |
| `aws.request_id` | AWS request ID from response |

### DynamoDB Attributes

When using `DynamoDBAttributeBuilder`:

| Attribute | Description |
|-----------|-------------|
| `aws.dynamodb.table_names` | Table name(s) involved |
| `aws.dynamodb.global_secondary_indexes` | GSI names (if applicable) |
| `aws.dynamodb.local_secondary_indexes` | LSI names (if applicable) |
| `aws.dynamodb.consumed_capacity` | Consumed capacity units |

### SQS Attributes

When using `SQSAttributeBuilder`:

| Attribute | Description |
|-----------|-------------|
| `messaging.system` | Always `aws_sqs` |
| `messaging.destination.name` | Queue name |
| `messaging.url` | Queue URL |

### SNS Attributes

When using `SNSAttributeBuilder`:

| Attribute | Description |
|-----------|-------------|
| `messaging.system` | Always `aws_sns` |
| `messaging.destination.name` | Topic name |

## Complete Example

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func main() {
	ctx := context.Background()

	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("aws-example"),
	)
	defer otelx.Shutdown(ctx)

	// Load AWS configuration
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("Failed to load AWS config: %v", err)
	}

	// Add global OpenTelemetry instrumentation
	otelaws.AppendMiddlewares(&cfg.APIOptions)

	// Create clients
	s3Client := s3.NewFromConfig(cfg)
	dynamoClient := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		// Override with DynamoDB-specific attributes
		otelaws.AppendMiddlewares(
			&o.APIOptions,
			otelaws.WithAttributeBuilder(otelaws.DynamoDBAttributeBuilder),
		)
	})

	// Run example operations
	if err := runExample(ctx, s3Client, dynamoClient); err != nil {
		log.Fatalf("Example failed: %v", err)
	}
}

func runExample(ctx context.Context, s3Client *s3.Client, dynamoClient *dynamodb.Client) error {
	tracer := otel.Tracer("aws-example")

	// Create parent span for the entire operation
	ctx, span := tracer.Start(ctx, "aws-operations")
	defer span.End()

	// List S3 buckets
	s3Result, err := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "S3 ListBuckets failed")
		return fmt.Errorf("list buckets: %w", err)
	}

	span.SetAttributes(attribute.Int("s3.bucket_count", len(s3Result.Buckets)))
	for _, bucket := range s3Result.Buckets {
		log.Printf("S3 Bucket: %s (created: %s)", *bucket.Name, bucket.CreationDate)
	}

	// List DynamoDB tables
	dynamoResult, err := dynamoClient.ListTables(ctx, &dynamodb.ListTablesInput{
		Limit: aws.Int32(10),
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "DynamoDB ListTables failed")
		return fmt.Errorf("list tables: %w", err)
	}

	span.SetAttributes(attribute.Int("dynamodb.table_count", len(dynamoResult.TableNames)))
	for _, tableName := range dynamoResult.TableNames {
		log.Printf("DynamoDB Table: %s", tableName)
	}

	return nil
}
```

## Custom Attribute Builder

Create custom attribute builders for services not covered by built-in builders:

```go
import (
	"context"

	"github.com/aws/smithy-go/middleware"
	"go.opentelemetry.io/otel/attribute"
)

func CustomLambdaAttributeBuilder(
	ctx context.Context,
	in middleware.InitializeInput,
	out middleware.InitializeOutput,
) []attribute.KeyValue {
	attrs := []attribute.KeyValue{
		attribute.String("faas.invoked_provider", "aws"),
	}

	// Add custom logic to extract Lambda-specific attributes
	// from the input parameters

	return attrs
}

// Use custom builder
otelaws.AppendMiddlewares(
	&cfg.APIOptions,
	otelaws.WithAttributeBuilder(CustomLambdaAttributeBuilder),
)
```

## Best Practices

1. **Apply instrumentation early** - Add `AppendMiddlewares` right after loading the AWS config before creating any clients

2. **Use service-specific builders** - For DynamoDB, SQS, and SNS, use the dedicated attribute builders for richer telemetry

3. **Combine with HTTP instrumentation** - AWS SDK uses HTTP under the hood; consider also instrumenting the HTTP transport for lower-level visibility

4. **Pass context everywhere** - Always use context-aware methods to ensure trace propagation

5. **Handle errors with spans** - Record errors on spans for better observability:
   ```go
   result, err := client.Operation(ctx, input)
   if err != nil {
       span.RecordError(err)
       span.SetStatus(codes.Error, err.Error())
   }
   ```

## References

- [otelaws package documentation](https://pkg.go.dev/go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws)
- [GitHub repository](https://github.com/open-telemetry/opentelemetry-go-contrib/tree/main/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws)
- [AWS SDK for Go v2](https://aws.github.io/aws-sdk-go-v2/)
- [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/)
