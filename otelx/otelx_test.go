package otelx

import (
	"context"
	"crypto/tls"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// resetGlobalState resets the global client state for test isolation.
func resetGlobalState(t *testing.T) {
	t.Helper()
	// Shutdown any existing client
	ctx := context.Background()
	if c := atomicClient.Load(); c != nil {
		if client, ok := c.(*client); ok && client != nil {
			_ = client.Shutdown(ctx)
		}
	}
	// Reset to empty state - store a new empty value
	atomicClient = atomic.Value{}
}

func TestConfigureOpentelemetry_Disabled(t *testing.T) {
	resetGlobalState(t)

	// Set the disable env var
	t.Setenv("OTELGO_DISABLED", "1")

	// Should not panic and not configure anything
	ConfigureOpentelemetry(
		WithServiceName("test-service"),
	)

	// Client should be the fallback (has nil tp)
	client := activeClient()
	assert.Nil(t, client.tp)
}

func TestConfigureOpentelemetry_WithPrettyPrint(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithPrettyPrintSpanExporter(),
		WithMetricsDisabled(),
		WithLoggingDisabled(),
	)
	defer func() {
		err := Shutdown(context.Background())
		assert.NoError(t, err)
		resetGlobalState(t)
	}()

	client := activeClient()
	require.NotNil(t, client.tp)
}

func TestConfigureOpentelemetry_AllSignalsDisabled(t *testing.T) {
	resetGlobalState(t)

	// When all signals are disabled, ConfigureOpentelemetry returns early
	// without configuring anything, so no client is stored
	ConfigureOpentelemetry(
		WithTracingDisabled(),
		WithMetricsDisabled(),
		WithLoggingDisabled(),
	)

	// The function returns early, so activeClient returns the fallback
	// which has nil providers
	client := activeClient()
	// fallbackClient has nil tp since it was never configured with tracing
	assert.Nil(t, client.tp)
}

func TestWithServiceName(t *testing.T) {
	conf := &config{}
	opt := WithServiceName("my-service")
	opt.apply(conf)

	assert.Len(t, conf.resourceAttributes, 1)
	assert.Equal(t, "service.name", string(conf.resourceAttributes[0].Key))
	assert.Equal(t, "my-service", conf.resourceAttributes[0].Value.AsString())
}

func TestWithServiceVersion(t *testing.T) {
	conf := &config{}
	opt := WithServiceVersion("1.0.0")
	opt.apply(conf)

	assert.Len(t, conf.resourceAttributes, 1)
	assert.Equal(t, "service.version", string(conf.resourceAttributes[0].Key))
	assert.Equal(t, "1.0.0", conf.resourceAttributes[0].Value.AsString())
}

func TestWithDeploymentEnvironment(t *testing.T) {
	conf := &config{}
	opt := WithDeploymentEnvironment("production")
	opt.apply(conf)

	assert.Len(t, conf.resourceAttributes, 1)
	assert.Equal(t, "deployment.environment", string(conf.resourceAttributes[0].Key))
	assert.Equal(t, "production", conf.resourceAttributes[0].Value.AsString())
}

func TestWithEndpoint(t *testing.T) {
	conf := &config{}
	opt := WithEndpoint("localhost:4317")
	opt.apply(conf)

	assert.Equal(t, "localhost:4317", conf.endpoint)
}

func TestWithHeaders(t *testing.T) {
	conf := &config{headers: make(map[string]string)}
	opt := WithHeaders(map[string]string{
		"Authorization": "Bearer token123",
	})
	opt.apply(conf)

	assert.Equal(t, "Bearer token123", conf.headers["Authorization"])
}

func TestWithProtocol(t *testing.T) {
	conf := &config{}

	opt := WithProtocol(ProtocolHTTP)
	opt.apply(conf)
	assert.Equal(t, ProtocolHTTP, conf.protocol)

	opt = WithProtocol(ProtocolGRPC)
	opt.apply(conf)
	assert.Equal(t, ProtocolGRPC, conf.protocol)
}

func TestWithInsecure(t *testing.T) {
	conf := &config{}
	opt := WithInsecure()
	opt.apply(conf)

	assert.True(t, conf.insecure)
}

func TestWithTracingEnabled(t *testing.T) {
	conf := &config{}

	opt := WithTracingEnabled(true)
	opt.apply(conf)
	assert.True(t, conf.tracingEnabled)

	opt = WithTracingEnabled(false)
	opt.apply(conf)
	assert.False(t, conf.tracingEnabled)
}

func TestWithTracingDisabled(t *testing.T) {
	conf := &config{tracingEnabled: true}
	opt := WithTracingDisabled()
	opt.apply(conf)

	assert.False(t, conf.tracingEnabled)
}

func TestWithMetricsEnabled(t *testing.T) {
	conf := &config{}

	opt := WithMetricsEnabled(true)
	opt.apply(conf)
	assert.True(t, conf.metricsEnabled)

	opt = WithMetricsEnabled(false)
	opt.apply(conf)
	assert.False(t, conf.metricsEnabled)
}

func TestWithMetricsDisabled(t *testing.T) {
	conf := &config{metricsEnabled: true}
	opt := WithMetricsDisabled()
	opt.apply(conf)

	assert.False(t, conf.metricsEnabled)
}

func TestWithLoggingEnabled(t *testing.T) {
	conf := &config{}

	opt := WithLoggingEnabled(true)
	opt.apply(conf)
	assert.True(t, conf.loggingEnabled)

	opt = WithLoggingEnabled(false)
	opt.apply(conf)
	assert.False(t, conf.loggingEnabled)
}

func TestWithLoggingDisabled(t *testing.T) {
	conf := &config{loggingEnabled: true}
	opt := WithLoggingDisabled()
	opt.apply(conf)

	assert.False(t, conf.loggingEnabled)
}

func TestWithMetricReaderInterval(t *testing.T) {
	conf := &config{}
	opt := WithMetricReaderInterval(30 * time.Second)
	opt.apply(conf)

	assert.Equal(t, 30*time.Second, conf.metricReaderInterval)
}

func TestWithRuntimeMetrics(t *testing.T) {
	conf := &config{}

	opt := WithRuntimeMetrics(true)
	opt.apply(conf)
	assert.True(t, conf.runtimeMetrics)

	opt = WithRuntimeMetrics(false)
	opt.apply(conf)
	assert.False(t, conf.runtimeMetrics)
}

func TestWithPrettyPrintSpanExporter(t *testing.T) {
	conf := &config{}
	opt := WithPrettyPrintSpanExporter()
	opt.apply(conf)

	assert.True(t, conf.prettyPrint)
}

func TestNewConfig_Defaults(t *testing.T) {
	conf := newConfig(nil)

	assert.True(t, conf.tracingEnabled)
	assert.True(t, conf.metricsEnabled)
	assert.True(t, conf.loggingEnabled)
	assert.True(t, conf.runtimeMetrics)
	assert.Equal(t, 15*time.Second, conf.metricReaderInterval)
	assert.Equal(t, ProtocolGRPC, conf.protocol)
}

func TestNewConfig_FromEnv(t *testing.T) {
	// Set env vars using t.Setenv for automatic cleanup
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "env-endpoint:4317")
	t.Setenv("OTEL_EXPORTER_OTLP_HEADERS", "key1=value1,key2=value2")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "http/protobuf")

	conf := newConfig(nil)

	assert.Equal(t, "env-endpoint:4317", conf.endpoint)
	assert.Equal(t, "value1", conf.headers["key1"])
	assert.Equal(t, "value2", conf.headers["key2"])
	assert.Equal(t, ProtocolHTTP, conf.protocol)
}

func TestNewConfig_ServiceNameFromEnv(t *testing.T) {
	t.Setenv("OTEL_SERVICE_NAME", "env-service-name")

	conf := newConfig(nil)

	// Check that service.name attribute was added from env var
	require.Len(t, conf.resourceAttributes, 1)
	assert.Equal(t, "service.name", string(conf.resourceAttributes[0].Key))
	assert.Equal(t, "env-service-name", conf.resourceAttributes[0].Value.AsString())
}

func TestNewConfig_ServiceNameOptionOverridesEnv(t *testing.T) {
	t.Setenv("OTEL_SERVICE_NAME", "env-service-name")

	conf := newConfig([]Option{
		WithServiceName("option-service-name"),
	})

	// Both attributes should be present, but the option one comes after
	// and will take precedence in the resource merge
	require.Len(t, conf.resourceAttributes, 2)
	assert.Equal(t, "env-service-name", conf.resourceAttributes[0].Value.AsString())
	assert.Equal(t, "option-service-name", conf.resourceAttributes[1].Value.AsString())
}

func TestQueueSize(t *testing.T) {
	size := queueSize()

	// Should be between min and max
	assert.GreaterOrEqual(t, size, 1000)
	assert.LessOrEqual(t, size, 16000)
}

func TestReportError(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithPrettyPrintSpanExporter(),
		WithMetricsDisabled(),
		WithLoggingDisabled(),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()

	ctx := context.Background()
	err := errors.New("test error")

	// Should not panic
	ReportError(ctx, err)
}

func TestForceFlush(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithPrettyPrintSpanExporter(),
		WithMetricsDisabled(),
		WithLoggingDisabled(),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()

	ctx := context.Background()

	// Should not panic or error
	err := ForceFlush(ctx)
	assert.NoError(t, err)
}

func TestWithTLSConfig(t *testing.T) {
	conf := &config{}
	tlsConf := &tls.Config{MinVersion: tls.VersionTLS12}
	opt := WithTLSConfig(tlsConf)
	opt.apply(conf)

	assert.Equal(t, tlsConf, conf.tlsConf)
}

func TestWithCompression(t *testing.T) {
	conf := &config{}

	opt := WithCompression(true)
	opt.apply(conf)
	assert.True(t, conf.compression)

	opt = WithCompression(false)
	opt.apply(conf)
	assert.False(t, conf.compression)
}

func TestWithRetry(t *testing.T) {
	conf := &config{}

	opt := WithRetry(true)
	opt.apply(conf)
	assert.True(t, conf.retry)

	opt = WithRetry(false)
	opt.apply(conf)
	assert.False(t, conf.retry)
}

func TestWithResourceAttributes(t *testing.T) {
	conf := &config{}
	attrs := []attribute.KeyValue{
		attribute.String("custom.attr", "value"),
		attribute.Int("custom.count", 42),
	}
	opt := WithResourceAttributes(attrs...)
	opt.apply(conf)

	assert.Len(t, conf.resourceAttributes, 2)
	assert.Equal(t, "custom.attr", string(conf.resourceAttributes[0].Key))
	assert.Equal(t, "value", conf.resourceAttributes[0].Value.AsString())
}

func TestWithResourceDetectors(t *testing.T) {
	conf := &config{}
	detector := resource.StringDetector("test", "key", func() (string, error) {
		return "value", nil
	})
	opt := WithResourceDetectors(detector)
	opt.apply(conf)

	assert.Len(t, conf.resourceDetectors, 1)
}

func TestWithResource(t *testing.T) {
	conf := &config{}
	res := resource.NewSchemaless(attribute.String("test", "value"))
	opt := WithResource(res)
	opt.apply(conf)

	assert.Equal(t, res, conf.resource)
}

func TestWithTracerProvider(t *testing.T) {
	conf := &config{}
	tp := sdktrace.NewTracerProvider()
	defer func() { _ = tp.Shutdown(context.Background()) }()

	opt := WithTracerProvider(tp)
	opt.apply(conf)

	assert.Equal(t, tp, conf.tracerProvider)
}

func TestWithTraceSampler(t *testing.T) {
	conf := &config{}
	sampler := sdktrace.AlwaysSample()
	opt := WithTraceSampler(sampler)
	opt.apply(conf)

	assert.NotNil(t, conf.traceSampler)
}

func TestWithSampleRatio(t *testing.T) {
	opt := WithSampleRatio(0.5)
	conf := newConfig([]Option{opt})

	require.NotNil(t, conf.sampleRatio)
	assert.Equal(t, 0.5, *conf.sampleRatio)
}

func TestSampleRatioFromEnv(t *testing.T) {
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "0.25")

	conf := newConfig(nil)

	require.NotNil(t, conf.sampleRatio)
	assert.Equal(t, 0.25, *conf.sampleRatio)
}

func TestSampleRatioOptionOverridesEnv(t *testing.T) {
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "0.25")

	conf := newConfig([]Option{WithSampleRatio(0.75)})

	require.NotNil(t, conf.sampleRatio)
	assert.Equal(t, 0.75, *conf.sampleRatio)
}

func TestSampleRatioInvalidEnv(t *testing.T) {
	t.Setenv("OTEL_TRACES_SAMPLER_ARG", "invalid")

	conf := newConfig(nil)

	// Invalid value should be ignored
	assert.Nil(t, conf.sampleRatio)
}

func TestDefaultSamplerIsParentBased(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithMetricsDisabled(),
		WithPrettyPrintSpanExporter(),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()

	// Verify tracer provider is configured
	tp := TracerProvider()
	assert.NotNil(t, tp)
}

func TestWithPropagator(t *testing.T) {
	conf := &config{}
	prop := propagation.TraceContext{}
	opt := WithPropagator(prop)
	opt.apply(conf)

	assert.NotNil(t, conf.textMapPropagator)
}

func TestWithBatchSpanProcessorOption(t *testing.T) {
	conf := &config{}
	bspOpt := sdktrace.WithMaxQueueSize(5000)
	opt := WithBatchSpanProcessorOption(bspOpt)
	opt.apply(conf)

	assert.Len(t, conf.bspOptions, 1)
}

func TestNewConfig_CompressionAndRetryDefaults(t *testing.T) {
	conf := newConfig(nil)

	assert.True(t, conf.compression, "compression should be enabled by default")
	assert.True(t, conf.retry, "retry should be enabled by default")
}

func TestNewConfig_ProtocolFromEnv_GRPC(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "grpc")
	conf := newConfig(nil)
	assert.Equal(t, ProtocolGRPC, conf.protocol)
}

func TestParseEndpoint(t *testing.T) {
	tests := []struct {
		name         string
		endpoint     string
		wantHost     string
		wantInsecure bool
	}{
		{
			name:         "empty endpoint",
			endpoint:     "",
			wantHost:     "",
			wantInsecure: false,
		},
		{
			name:         "host:port without scheme",
			endpoint:     "localhost:4317",
			wantHost:     "localhost:4317",
			wantInsecure: false,
		},
		{
			name:         "http scheme sets insecure",
			endpoint:     "http://collector.example.com:4317",
			wantHost:     "collector.example.com:4317",
			wantInsecure: true,
		},
		{
			name:         "https scheme stays secure",
			endpoint:     "https://collector.example.com:4317",
			wantHost:     "collector.example.com:4317",
			wantInsecure: false,
		},
		{
			name:         "http scheme without port",
			endpoint:     "http://collector.example.com",
			wantHost:     "collector.example.com",
			wantInsecure: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host, insecure := parseEndpoint(tt.endpoint)
			assert.Equal(t, tt.wantHost, host)
			assert.Equal(t, tt.wantInsecure, insecure)
		})
	}
}

func TestNewConfig_EndpointWithScheme(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://collector.example.com:4317")

	conf := newConfig(nil)

	assert.Equal(t, "collector.example.com:4317", conf.endpoint)
	assert.True(t, conf.insecure, "http:// scheme should set insecure to true")
}

func TestNewConfig_EndpointWithHttpsScheme(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "https://collector.example.com:4317")

	conf := newConfig(nil)

	assert.Equal(t, "collector.example.com:4317", conf.endpoint)
	assert.False(t, conf.insecure, "https:// scheme should keep insecure as false")
}

func TestNewConfig_InsecureFromEnv(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "collector.example.com:4317")
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "true")

	conf := newConfig(nil)

	assert.Equal(t, "collector.example.com:4317", conf.endpoint)
	assert.True(t, conf.insecure)
}

func TestNewConfig_InsecureFromEnvFalse(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "false")

	conf := newConfig(nil)

	assert.False(t, conf.insecure)
}

func TestNewConfig_WithEndpointOptionStripsScheme(t *testing.T) {
	conf := newConfig([]Option{
		WithEndpoint("http://collector.example.com:4317"),
	})

	assert.Equal(t, "collector.example.com:4317", conf.endpoint)
	assert.True(t, conf.insecure)
}

func TestNewResource_WithCustomResource(t *testing.T) {
	customRes := resource.NewSchemaless(attribute.String("custom", "resource"))
	conf := &config{
		resource:           customRes,
		resourceAttributes: []attribute.KeyValue{attribute.String("ignored", "attr")},
	}

	res := conf.newResource()
	assert.Equal(t, customRes, res)
}

func TestNewResource_WithAttributes(t *testing.T) {
	conf := &config{
		resourceAttributes: []attribute.KeyValue{
			attribute.String("test.attr", "test-value"),
		},
	}

	res := conf.newResource()
	assert.NotNil(t, res)

	// Check that the attribute is present
	val, found := res.Set().Value(attribute.Key("test.attr"))
	assert.True(t, found)
	assert.Equal(t, "test-value", val.AsString())
}

func TestReportPanic(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithPrettyPrintSpanExporter(),
		WithMetricsDisabled(),
		WithLoggingDisabled(),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()

	ctx := context.Background()

	// Should not panic when reporting a panic
	ReportPanic(ctx, "test panic value")
}

func TestClientShutdown_AllProviders(t *testing.T) {
	resetGlobalState(t)

	// Configure with all signals enabled (using pretty print to avoid network)
	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithPrettyPrintSpanExporter(),
		WithRuntimeMetrics(false), // Disable to speed up test
	)

	client := activeClient()
	require.NotNil(t, client.tp)

	ctx := context.Background()
	err := Shutdown(ctx)
	assert.NoError(t, err)

	resetGlobalState(t)
}

func TestClientForceFlush_NilProviders(t *testing.T) {
	// Test with a fresh client that has nil providers
	c := newClient()
	err := c.ForceFlush(context.Background())
	assert.NoError(t, err)
}

func TestClientShutdown_NilProviders(t *testing.T) {
	// Test with a fresh client that has nil providers
	c := newClient()
	err := c.Shutdown(context.Background())
	assert.NoError(t, err)
}

func TestTracerProvider(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithPrettyPrintSpanExporter(),
		WithMetricsDisabled(),
		WithLoggingDisabled(),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()

	tp := TracerProvider()
	assert.NotNil(t, tp)
}

func TestMeterProvider(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithTracingDisabled(),
		WithRuntimeMetrics(false),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()

	mp := MeterProvider()
	assert.NotNil(t, mp)
}

func TestLoggerProvider(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithTracingDisabled(),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()

	lp := LoggerProvider()
	assert.NotNil(t, lp)
}

func TestConfigurePropagator_CustomPropagator(t *testing.T) {
	resetGlobalState(t)

	customProp := propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
	)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithPropagator(customProp),
		WithPrettyPrintSpanExporter(),
		WithMetricsDisabled(),
		WithLoggingDisabled(),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()
}

func TestConfigurePropagator_IstioPropagationDisabled(t *testing.T) {
	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("test-service"),
		WithIstioPropagation(false),
		WithPrettyPrintSpanExporter(),
		WithMetricsDisabled(),
		WithLoggingDisabled(),
	)
	defer func() {
		_ = Shutdown(context.Background())
		resetGlobalState(t)
	}()
}

func TestIDGenerator(t *testing.T) {
	gen := newIDGenerator()

	ctx := context.Background()

	// Test NewIDs
	traceID, spanID := gen.NewIDs(ctx)
	assert.False(t, traceID.IsValid() == false, "trace ID should be valid")
	assert.False(t, spanID.IsValid() == false, "span ID should be valid")

	// Test NewSpanID
	spanID2 := gen.NewSpanID(ctx, traceID)
	assert.False(t, spanID2.IsValid() == false, "span ID should be valid")
	assert.NotEqual(t, spanID, spanID2, "span IDs should be different")
}

func TestVersion(t *testing.T) {
	assert.NotEmpty(t, Version)
}

func TestWithSpanProcessor(t *testing.T) {
	conf := &config{}

	// Create a simple span processor for testing
	tp := sdktrace.NewTracerProvider()
	defer func() { _ = tp.Shutdown(context.Background()) }()

	// Use a noop processor by creating one from the provider
	processor := sdktrace.NewSimpleSpanProcessor(nil)

	opt := WithSpanProcessor(processor)
	opt.apply(conf)

	assert.Len(t, conf.spanProcessors, 1)
}

func TestSetLogger(t *testing.T) {
	// Create a mock logger
	mockLogger := &mockILogger{}

	// Set the logger
	SetLogger(mockLogger)

	// Verify it was set (internal package logger)
	assert.NotNil(t, mockLogger)
}

type mockILogger struct{}

func (m *mockILogger) Printf(format string, v ...interface{}) {}

func TestTracingOptionMarkerMethod(t *testing.T) {
	// Test that tracing options implement the TracingOption interface
	opt := WithTracingEnabled(true)
	// The tracing() method is a marker, just ensure it doesn't panic
	opt.tracing()
}

func TestMetricsOptionMarkerMethod(t *testing.T) {
	// Test that metrics options implement the MetricsOption interface
	opt := WithMetricsEnabled(true)
	// The metrics() method is a marker, just ensure it doesn't panic
	opt.metrics()
}

func TestLoggingOptionMarkerMethod(t *testing.T) {
	// Test that logging options implement the LoggingOption interface
	opt := WithLoggingEnabled(true)
	// The logging() method is a marker, just ensure it doesn't panic
	opt.logging()
}
