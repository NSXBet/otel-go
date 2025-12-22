package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func main() {
	// Configure OpenTelemetry
	otelx.ConfigureOpentelemetry(
		otelx.WithPrettyPrintSpanExporter(), // Print spans to stdout for demo
	)
	defer otelx.Shutdown(context.Background())

	// Create an instrumented HTTP client
	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	// Make a request - spans are created automatically
	ctx := context.Background()
	if err := makeRequest(ctx, client, "https://httpbin.org/get"); err != nil {
		log.Fatal(err)
	}
}

func makeRequest(ctx context.Context, client *http.Client, url string) error {
	// Create a parent span for the operation
	tracer := otel.Tracer("http-client-example")
	ctx, span := tracer.Start(ctx, "fetch-data")
	defer span.End()

	// Add custom attributes
	span.SetAttributes(attribute.String("request.url", url))

	// Create request with context (required for trace propagation)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	// Execute request - otelhttp automatically creates a child span
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	span.SetAttributes(
		attribute.Int("response.status_code", resp.StatusCode),
		attribute.Int("response.body_size", len(body)),
	)

	fmt.Printf("Response status: %s\n", resp.Status)
	fmt.Printf("Response body: %s\n", string(body[:min(200, len(body))]))

	return nil
}
