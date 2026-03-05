package otelx

import (
	"context"
	"crypto/tls"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/nsxbet/otel-go/internal"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

// Protocol defines the OTLP protocol to use.
type Protocol string

const (
	// ProtocolGRPC uses gRPC for OTLP export.
	ProtocolGRPC Protocol = "grpc"
	// ProtocolHTTP uses HTTP/protobuf for OTLP export.
	ProtocolHTTP Protocol = "http/protobuf"
)

type config struct {
	// Endpoint configuration
	endpoint    string
	headers     map[string]string
	protocol    Protocol
	insecure    bool
	tlsConf     *tls.Config
	compression bool
	retry       bool

	// Resource configuration
	resourceAttributes []attribute.KeyValue
	resourceDetectors  []resource.Detector
	resource           *resource.Resource

	// Tracing options
	tracingEnabled    bool
	textMapPropagator propagation.TextMapPropagator
	tracerProvider    *sdktrace.TracerProvider
	traceSampler      sdktrace.Sampler
	sampleRatio       *float64
	spanProcessors    []sdktrace.SpanProcessor
	prettyPrint       bool
	bspOptions        []sdktrace.BatchSpanProcessorOption
	istioPropagation  bool

	// Metrics options
	metricsEnabled       bool
	metricOptions        []metric.Option
	metricReaderInterval time.Duration
	runtimeMetrics       bool

	// Logging options
	loggingEnabled bool
}

func newConfig(opts []Option) *config {
	conf := &config{
		tracingEnabled:       true,
		metricsEnabled:       true,
		loggingEnabled:       true,
		runtimeMetrics:       true,
		metricReaderInterval: 15 * time.Second,
		protocol:             ProtocolGRPC,
		headers:              make(map[string]string),
		istioPropagation:     true,
		compression:          true,
		retry:                true,
	}

	// Read from environment variables
	if endpoint, ok := os.LookupEnv("OTEL_EXPORTER_OTLP_ENDPOINT"); ok {
		conf.endpoint = endpoint
	}

	if headers, ok := os.LookupEnv("OTEL_EXPORTER_OTLP_HEADERS"); ok {
		for _, h := range strings.Split(headers, ",") {
			if parts := strings.SplitN(h, "=", 2); len(parts) == 2 {
				conf.headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
			}
		}
	}

	if protocol, ok := os.LookupEnv("OTEL_EXPORTER_OTLP_PROTOCOL"); ok {
		switch strings.ToLower(protocol) {
		case "grpc":
			conf.protocol = ProtocolGRPC
		case "http/protobuf", "http":
			conf.protocol = ProtocolHTTP
		}
	}

	// Read service name from OTEL_SERVICE_NAME
	if serviceName, ok := os.LookupEnv("OTEL_SERVICE_NAME"); ok {
		conf.resourceAttributes = append(conf.resourceAttributes,
			semconv.ServiceNameKey.String(serviceName))
	}

	// Read insecure setting from OTEL_EXPORTER_OTLP_INSECURE
	if v, ok := os.LookupEnv("OTEL_EXPORTER_OTLP_INSECURE"); ok {
		if b, err := strconv.ParseBool(v); err == nil && b {
			conf.insecure = true
		}
	}

	// Read sample ratio from OTEL_TRACES_SAMPLER_ARG
	if arg, ok := os.LookupEnv("OTEL_TRACES_SAMPLER_ARG"); ok {
		if ratio, err := strconv.ParseFloat(arg, 64); err == nil {
			conf.sampleRatio = &ratio
		}
	}

	for _, opt := range opts {
		opt.apply(conf)
	}

	// Parse endpoint URL: extract host:port and infer insecure from http:// scheme.
	if host, isInsecure := parseEndpoint(conf.endpoint); host != "" {
		conf.endpoint = host
		if isInsecure {
			conf.insecure = true
		}
	}

	return conf
}

func (conf *config) newResource() *resource.Resource {
	if conf.resource != nil {
		if len(conf.resourceAttributes) > 0 {
			internal.Logger.Printf("WithResource overrides WithResourceAttributes (discarding %v)",
				conf.resourceAttributes)
		}
		if len(conf.resourceDetectors) > 0 {
			internal.Logger.Printf("WithResource overrides WithResourceDetectors (discarding %v)",
				conf.resourceDetectors)
		}
		return conf.resource
	}

	ctx := context.TODO()

	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithOS(),
		resource.WithProcess(),
		resource.WithContainer(),
		resource.WithDetectors(conf.resourceDetectors...),
		resource.WithAttributes(conf.resourceAttributes...))
	if err != nil {
		otel.Handle(err)
		return resource.Environment()
	}
	return res
}

// parseEndpoint extracts host:port from an endpoint that may contain a URL scheme.
// Returns the cleaned host:port and whether the scheme indicates insecure (http).
// If the endpoint has no scheme or is not a valid URL, it is returned as-is.
func parseEndpoint(endpoint string) (string, bool) {
	if endpoint == "" {
		return "", false
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return endpoint, false
	}
	return u.Host, u.Scheme == "http"
}

// Option is the interface for configuration options.
type Option interface {
	apply(conf *config)
}

type option func(conf *config)

func (fn option) apply(conf *config) {
	fn(conf)
}

// WithEndpoint configures the OTLP endpoint.
// The default is to use OTEL_EXPORTER_OTLP_ENDPOINT environment variable.
func WithEndpoint(endpoint string) Option {
	return option(func(conf *config) {
		conf.endpoint = endpoint
	})
}

// WithHeaders configures custom headers for the OTLP exporter.
// This is useful for authentication with backends that require API keys.
// The default is to use OTEL_EXPORTER_OTLP_HEADERS environment variable.
func WithHeaders(headers map[string]string) Option {
	return option(func(conf *config) {
		for k, v := range headers {
			conf.headers[k] = v
		}
	})
}

// WithProtocol configures the OTLP protocol (gRPC or HTTP).
// The default is gRPC. Use OTEL_EXPORTER_OTLP_PROTOCOL env var to override.
func WithProtocol(protocol Protocol) Option {
	return option(func(conf *config) {
		conf.protocol = protocol
	})
}

// WithInsecure allows insecure (non-TLS) connections.
func WithInsecure() Option {
	return option(func(conf *config) {
		conf.insecure = true
	})
}

// WithTLSConfig configures custom TLS settings for the OTLP exporter.
func WithTLSConfig(tlsConf *tls.Config) Option {
	return option(func(conf *config) {
		conf.tlsConf = tlsConf
	})
}

// WithCompression enables or disables gzip compression for OTLP exports.
// Compression significantly reduces network bandwidth (60-80% reduction).
// The default is true (compression enabled).
func WithCompression(on bool) Option {
	return option(func(conf *config) {
		conf.compression = on
	})
}

// WithRetry enables or disables automatic retry on transient export failures.
// When enabled, exports are retried with exponential backoff.
// The default is true (retry enabled).
func WithRetry(on bool) Option {
	return option(func(conf *config) {
		conf.retry = on
	})
}

// WithServiceName configures the `service.name` resource attribute.
func WithServiceName(serviceName string) Option {
	return option(func(conf *config) {
		attr := semconv.ServiceNameKey.String(serviceName)
		conf.resourceAttributes = append(conf.resourceAttributes, attr)
	})
}

// WithServiceVersion configures the `service.version` resource attribute.
func WithServiceVersion(serviceVersion string) Option {
	return option(func(conf *config) {
		attr := semconv.ServiceVersionKey.String(serviceVersion)
		conf.resourceAttributes = append(conf.resourceAttributes, attr)
	})
}

// WithDeploymentEnvironment configures the `deployment.environment` resource attribute.
func WithDeploymentEnvironment(env string) Option {
	return option(func(conf *config) {
		attr := semconv.DeploymentEnvironmentKey.String(env)
		conf.resourceAttributes = append(conf.resourceAttributes, attr)
	})
}

// WithResourceAttributes configures additional resource attributes.
// The default is to use OTEL_RESOURCE_ATTRIBUTES env var.
func WithResourceAttributes(attrs ...attribute.KeyValue) Option {
	return option(func(conf *config) {
		conf.resourceAttributes = append(conf.resourceAttributes, attrs...)
	})
}

// WithResourceDetectors adds resource detectors for automatic resource discovery.
func WithResourceDetectors(detectors ...resource.Detector) Option {
	return option(func(conf *config) {
		conf.resourceDetectors = append(conf.resourceDetectors, detectors...)
	})
}

// WithResource overrides the entire resource configuration.
// This takes precedence over WithResourceAttributes and WithResourceDetectors.
func WithResource(resource *resource.Resource) Option {
	return option(func(conf *config) {
		conf.resource = resource
	})
}

// TracingOption is an option that configures tracing.
type TracingOption interface {
	Option
	tracing()
}

type tracingOption func(conf *config)

var _ TracingOption = (*tracingOption)(nil)

func (fn tracingOption) apply(conf *config) {
	fn(conf)
}

func (fn tracingOption) tracing() {}

// WithTracingEnabled enables or disables tracing.
func WithTracingEnabled(on bool) TracingOption {
	return tracingOption(func(conf *config) {
		conf.tracingEnabled = on
	})
}

// WithTracingDisabled disables tracing.
func WithTracingDisabled() TracingOption {
	return WithTracingEnabled(false)
}

// WithTracerProvider sets a custom tracer provider.
// When this option is used, otelx will not create its own tracer provider.
func WithTracerProvider(provider *sdktrace.TracerProvider) TracingOption {
	return tracingOption(func(conf *config) {
		conf.tracerProvider = provider
	})
}

// WithTraceSampler configures the trace sampler.
// This takes precedence over WithSampleRatio.
func WithTraceSampler(sampler sdktrace.Sampler) TracingOption {
	return tracingOption(func(conf *config) {
		conf.traceSampler = sampler
	})
}

// WithSampleRatio configures the trace sampling ratio (0.0 to 1.0).
// This sets up a ParentBased(TraceIDRatioBased(ratio)) sampler.
// For child spans, the parent's sampling decision is respected.
// For root spans, the ratio determines the sampling probability.
// Default is 1.0 (100% sampling). Can also be set via OTEL_TRACES_SAMPLER_ARG env var.
func WithSampleRatio(ratio float64) TracingOption {
	return tracingOption(func(conf *config) {
		conf.sampleRatio = &ratio
	})
}

// WithSpanProcessor adds an additional span processor.
func WithSpanProcessor(sp sdktrace.SpanProcessor) TracingOption {
	return tracingOption(func(conf *config) {
		conf.spanProcessors = append(conf.spanProcessors, sp)
	})
}

// WithPropagator sets the global TextMapPropagator.
// The default is TraceContext + Baggage composite propagator.
func WithPropagator(propagator propagation.TextMapPropagator) TracingOption {
	return tracingOption(func(conf *config) {
		conf.textMapPropagator = propagator
	})
}

// WithPrettyPrintSpanExporter adds a span exporter that prints spans to stdout.
// Useful for debugging or development.
func WithPrettyPrintSpanExporter() TracingOption {
	return tracingOption(func(conf *config) {
		conf.prettyPrint = true
	})
}

// WithBatchSpanProcessorOption configures the batch span processor.
func WithBatchSpanProcessorOption(opts ...sdktrace.BatchSpanProcessorOption) TracingOption {
	return tracingOption(func(conf *config) {
		conf.bspOptions = append(conf.bspOptions, opts...)
	})
}

// WithIstioPropagation enables or disables Istio-compatible propagation.
// When enabled (the default), the propagator includes B3 multi-header format
// and x-request-id header propagation alongside TraceContext and Baggage.
func WithIstioPropagation(on bool) TracingOption {
	return tracingOption(func(conf *config) {
		conf.istioPropagation = on
	})
}

// MetricsOption is an option that configures metrics.
type MetricsOption interface {
	Option
	metrics()
}

type metricsOption func(conf *config)

var _ MetricsOption = (*metricsOption)(nil)

func (fn metricsOption) apply(conf *config) {
	fn(conf)
}

func (fn metricsOption) metrics() {}

// WithMetricsEnabled enables or disables metrics.
func WithMetricsEnabled(on bool) MetricsOption {
	return metricsOption(func(conf *config) {
		conf.metricsEnabled = on
	})
}

// WithMetricsDisabled disables metrics.
func WithMetricsDisabled() MetricsOption {
	return WithMetricsEnabled(false)
}

// WithMetricOption adds SDK metric options.
func WithMetricOption(options ...metric.Option) MetricsOption {
	return metricsOption(func(conf *config) {
		conf.metricOptions = append(conf.metricOptions, options...)
	})
}

// WithMetricReaderInterval sets the interval for the periodic metric reader.
// The default is 15 seconds.
func WithMetricReaderInterval(d time.Duration) MetricsOption {
	return metricsOption(func(conf *config) {
		conf.metricReaderInterval = d
	})
}

// WithRuntimeMetrics enables or disables automatic runtime metrics collection.
// The default is true.
func WithRuntimeMetrics(on bool) MetricsOption {
	return metricsOption(func(conf *config) {
		conf.runtimeMetrics = on
	})
}

// LoggingOption is an option that configures logging.
type LoggingOption interface {
	Option
	logging()
}

type loggingOption func(conf *config)

var _ LoggingOption = (*loggingOption)(nil)

func (fn loggingOption) apply(conf *config) {
	fn(conf)
}

func (fn loggingOption) logging() {}

// WithLoggingEnabled enables or disables logging.
func WithLoggingEnabled(on bool) LoggingOption {
	return loggingOption(func(conf *config) {
		conf.loggingEnabled = on
	})
}

// WithLoggingDisabled disables logging.
func WithLoggingDisabled() LoggingOption {
	return WithLoggingEnabled(false)
}
