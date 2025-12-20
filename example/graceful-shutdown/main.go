// Package main demonstrates graceful shutdown of OpenTelemetry with otelx.
//
// This example shows how to properly handle shutdown signals (SIGINT, SIGTERM)
// and ensure all telemetry data is flushed before the application exits.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nsxbet/otel-go/otelx"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func main() {
	// Create a root context that we'll cancel on shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Configure OpenTelemetry
	otelx.ConfigureOpentelemetry(
		otelx.WithServiceName("graceful-shutdown-example"),
		otelx.WithServiceVersion("1.0.0"),
		otelx.WithDeploymentEnvironment("development"),
		// Uncomment to export to an OTLP collector:
		// otelx.WithEndpoint("localhost:4317"),
		// otelx.WithInsecure(),
		// For debugging:
		otelx.WithPrettyPrintSpanExporter(),
		// Disable metrics and logs for this example:
		otelx.WithMetricsDisabled(),
		otelx.WithLoggingDisabled(),
	)

	// Set up HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRequest)
	mux.HandleFunc("/health", handleHealth)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Channel to receive shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Channel to signal server has stopped
	serverDone := make(chan struct{})

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
		close(serverDone)
	}()

	// Wait for shutdown signal
	sig := <-sigCh
	log.Printf("Received signal: %v, initiating graceful shutdown...", sig)

	// Cancel the root context to signal all operations to stop
	cancel()

	// Create a timeout context for shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Shutdown HTTP server first (stop accepting new requests)
	log.Println("Shutting down HTTP server...")
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	// Wait for server to finish
	<-serverDone

	// Force flush any pending telemetry data
	log.Println("Flushing telemetry data...")
	if err := otelx.ForceFlush(shutdownCtx); err != nil {
		log.Printf("Telemetry flush error: %v", err)
	}

	// Shutdown OpenTelemetry providers
	log.Println("Shutting down OpenTelemetry...")
	if err := otelx.Shutdown(shutdownCtx); err != nil {
		log.Printf("OpenTelemetry shutdown error: %v", err)
	}

	log.Println("Graceful shutdown complete")
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("graceful-shutdown-example")

	// Start a span for this request
	ctx, span := tracer.Start(r.Context(), "handleRequest")
	defer span.End()

	// Add request attributes
	span.SetAttributes(
		attribute.String("http.method", r.Method),
		attribute.String("http.path", r.URL.Path),
		attribute.String("http.user_agent", r.UserAgent()),
	)

	// Simulate some work
	if err := doWork(ctx); err != nil {
		span.RecordError(err)
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintln(w, "Hello, World!")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintln(w, "OK")
}

func doWork(ctx context.Context) error {
	tracer := otel.Tracer("graceful-shutdown-example")

	_, span := tracer.Start(ctx, "doWork")
	defer span.End()

	// Simulate work that respects context cancellation
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(50 * time.Millisecond):
		return nil
	}
}
