package otelx

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// Retry configuration constants for OTLP exporters.
const (
	retryInitialInterval = 1 * time.Second
	retryMaxInterval     = 5 * time.Second
	retryMaxElapsedTime  = 30 * time.Second
)

// createTraceExporter creates a trace exporter based on the protocol configuration.
func createTraceExporter(ctx context.Context, conf *config) (sdktrace.SpanExporter, error) {
	if conf.protocol == ProtocolHTTP {
		return createHTTPTraceExporter(ctx, conf)
	}
	return createGRPCTraceExporter(ctx, conf)
}

func createHTTPTraceExporter(ctx context.Context, conf *config) (sdktrace.SpanExporter, error) {
	opts := []otlptracehttp.Option{}

	if conf.endpoint != "" {
		opts = append(opts, otlptracehttp.WithEndpoint(conf.endpoint))
	}

	if len(conf.headers) > 0 {
		opts = append(opts, otlptracehttp.WithHeaders(conf.headers))
	}

	if conf.insecure {
		opts = append(opts, otlptracehttp.WithInsecure())
	}

	if conf.tlsConf != nil {
		opts = append(opts, otlptracehttp.WithTLSClientConfig(conf.tlsConf))
	}

	if conf.compression {
		opts = append(opts, otlptracehttp.WithCompression(otlptracehttp.GzipCompression))
	}

	if conf.retry {
		opts = append(opts, otlptracehttp.WithRetry(otlptracehttp.RetryConfig{
			Enabled:         true,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			MaxElapsedTime:  retryMaxElapsedTime,
		}))
	}

	return otlptracehttp.New(ctx, opts...)
}

func createGRPCTraceExporter(ctx context.Context, conf *config) (sdktrace.SpanExporter, error) {
	opts := []otlptracegrpc.Option{}

	if conf.endpoint != "" {
		opts = append(opts, otlptracegrpc.WithEndpoint(conf.endpoint))
	}

	if len(conf.headers) > 0 {
		opts = append(opts, otlptracegrpc.WithHeaders(conf.headers))
	}

	if conf.insecure {
		opts = append(opts, otlptracegrpc.WithTLSCredentials(insecure.NewCredentials()))
	} else if conf.tlsConf != nil {
		opts = append(opts, otlptracegrpc.WithTLSCredentials(credentials.NewTLS(conf.tlsConf)))
	}

	if conf.compression {
		opts = append(opts, otlptracegrpc.WithCompressor("gzip"))
	}

	if conf.retry {
		opts = append(opts, otlptracegrpc.WithRetry(otlptracegrpc.RetryConfig{
			Enabled:         true,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			MaxElapsedTime:  retryMaxElapsedTime,
		}))
	}

	return otlptracegrpc.New(ctx, opts...)
}

// createMetricExporter creates a metric exporter based on the protocol configuration.
func createMetricExporter(ctx context.Context, conf *config) (sdkmetric.Exporter, error) {
	if conf.protocol == ProtocolHTTP {
		return createHTTPMetricExporter(ctx, conf)
	}
	return createGRPCMetricExporter(ctx, conf)
}

func createHTTPMetricExporter(ctx context.Context, conf *config) (sdkmetric.Exporter, error) {
	opts := []otlpmetrichttp.Option{}

	if conf.endpoint != "" {
		opts = append(opts, otlpmetrichttp.WithEndpoint(conf.endpoint))
	}

	if len(conf.headers) > 0 {
		opts = append(opts, otlpmetrichttp.WithHeaders(conf.headers))
	}

	if conf.insecure {
		opts = append(opts, otlpmetrichttp.WithInsecure())
	}

	if conf.tlsConf != nil {
		opts = append(opts, otlpmetrichttp.WithTLSClientConfig(conf.tlsConf))
	}

	if conf.compression {
		opts = append(opts, otlpmetrichttp.WithCompression(otlpmetrichttp.GzipCompression))
	}

	if conf.retry {
		opts = append(opts, otlpmetrichttp.WithRetry(otlpmetrichttp.RetryConfig{
			Enabled:         true,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			MaxElapsedTime:  retryMaxElapsedTime,
		}))
	}

	return otlpmetrichttp.New(ctx, opts...)
}

func createGRPCMetricExporter(ctx context.Context, conf *config) (sdkmetric.Exporter, error) {
	opts := []otlpmetricgrpc.Option{}

	if conf.endpoint != "" {
		opts = append(opts, otlpmetricgrpc.WithEndpoint(conf.endpoint))
	}

	if len(conf.headers) > 0 {
		opts = append(opts, otlpmetricgrpc.WithHeaders(conf.headers))
	}

	if conf.insecure {
		opts = append(opts, otlpmetricgrpc.WithTLSCredentials(insecure.NewCredentials()))
	} else if conf.tlsConf != nil {
		opts = append(opts, otlpmetricgrpc.WithTLSCredentials(credentials.NewTLS(conf.tlsConf)))
	}

	if conf.compression {
		opts = append(opts, otlpmetricgrpc.WithCompressor("gzip"))
	}

	if conf.retry {
		opts = append(opts, otlpmetricgrpc.WithRetry(otlpmetricgrpc.RetryConfig{
			Enabled:         true,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			MaxElapsedTime:  retryMaxElapsedTime,
		}))
	}

	return otlpmetricgrpc.New(ctx, opts...)
}

// createLogExporter creates a log exporter based on the protocol configuration.
func createLogExporter(ctx context.Context, conf *config) (sdklog.Exporter, error) {
	if conf.protocol == ProtocolHTTP {
		return createHTTPLogExporter(ctx, conf)
	}
	return createGRPCLogExporter(ctx, conf)
}

func createHTTPLogExporter(ctx context.Context, conf *config) (sdklog.Exporter, error) {
	opts := []otlploghttp.Option{}

	if conf.endpoint != "" {
		opts = append(opts, otlploghttp.WithEndpoint(conf.endpoint))
	}

	if len(conf.headers) > 0 {
		opts = append(opts, otlploghttp.WithHeaders(conf.headers))
	}

	if conf.insecure {
		opts = append(opts, otlploghttp.WithInsecure())
	}

	if conf.tlsConf != nil {
		opts = append(opts, otlploghttp.WithTLSClientConfig(conf.tlsConf))
	}

	if conf.compression {
		opts = append(opts, otlploghttp.WithCompression(otlploghttp.GzipCompression))
	}

	if conf.retry {
		opts = append(opts, otlploghttp.WithRetry(otlploghttp.RetryConfig{
			Enabled:         true,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			MaxElapsedTime:  retryMaxElapsedTime,
		}))
	}

	return otlploghttp.New(ctx, opts...)
}

func createGRPCLogExporter(ctx context.Context, conf *config) (sdklog.Exporter, error) {
	opts := []otlploggrpc.Option{}

	if conf.endpoint != "" {
		opts = append(opts, otlploggrpc.WithEndpoint(conf.endpoint))
	}

	if len(conf.headers) > 0 {
		opts = append(opts, otlploggrpc.WithHeaders(conf.headers))
	}

	if conf.insecure {
		opts = append(opts, otlploggrpc.WithDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())))
	} else if conf.tlsConf != nil {
		opts = append(opts, otlploggrpc.WithDialOption(grpc.WithTransportCredentials(credentials.NewTLS(conf.tlsConf))))
	}

	if conf.compression {
		opts = append(opts, otlploggrpc.WithCompressor("gzip"))
	}

	if conf.retry {
		opts = append(opts, otlploggrpc.WithRetry(otlploggrpc.RetryConfig{
			Enabled:         true,
			InitialInterval: retryInitialInterval,
			MaxInterval:     retryMaxInterval,
			MaxElapsedTime:  retryMaxElapsedTime,
		}))
	}

	return otlploggrpc.New(ctx, opts...)
}
