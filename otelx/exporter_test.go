package otelx

import (
	"context"
	"crypto/tls"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	collectorlogspb "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	collectormetricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	collectortracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// mockTraceService implements the OTLP trace service for testing.
type mockTraceService struct {
	collectortracepb.UnimplementedTraceServiceServer
	requests []*collectortracepb.ExportTraceServiceRequest
}

func (m *mockTraceService) Export(
	ctx context.Context,
	req *collectortracepb.ExportTraceServiceRequest,
) (*collectortracepb.ExportTraceServiceResponse, error) {
	m.requests = append(m.requests, req)
	return &collectortracepb.ExportTraceServiceResponse{}, nil
}

// mockMetricsService implements the OTLP metrics service for testing.
type mockMetricsService struct {
	collectormetricspb.UnimplementedMetricsServiceServer
	requests []*collectormetricspb.ExportMetricsServiceRequest
}

func (m *mockMetricsService) Export(
	ctx context.Context,
	req *collectormetricspb.ExportMetricsServiceRequest,
) (*collectormetricspb.ExportMetricsServiceResponse, error) {
	m.requests = append(m.requests, req)
	return &collectormetricspb.ExportMetricsServiceResponse{}, nil
}

// mockLogsService implements the OTLP logs service for testing.
type mockLogsService struct {
	collectorlogspb.UnimplementedLogsServiceServer
	requests []*collectorlogspb.ExportLogsServiceRequest
}

func (m *mockLogsService) Export(
	ctx context.Context,
	req *collectorlogspb.ExportLogsServiceRequest,
) (*collectorlogspb.ExportLogsServiceResponse, error) {
	m.requests = append(m.requests, req)
	return &collectorlogspb.ExportLogsServiceResponse{}, nil
}

// startMockOTLPServer starts a mock OTLP gRPC server for testing.
func startMockOTLPServer(t *testing.T) (string, func()) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	server := grpc.NewServer()
	collectortracepb.RegisterTraceServiceServer(server, &mockTraceService{})
	collectormetricspb.RegisterMetricsServiceServer(server, &mockMetricsService{})
	collectorlogspb.RegisterLogsServiceServer(server, &mockLogsService{})

	go func() {
		_ = server.Serve(listener)
	}()

	cleanup := func() {
		server.GracefulStop()
		_ = listener.Close()
	}

	return listener.Addr().String(), cleanup
}

func TestCreateGRPCTraceExporter(t *testing.T) {
	endpoint, cleanup := startMockOTLPServer(t)
	defer cleanup()

	ctx := context.Background()
	conf := &config{
		endpoint:    endpoint,
		insecure:    true,
		compression: true,
		retry:       true,
		headers:     map[string]string{"test-header": "test-value"},
	}

	exp, err := createGRPCTraceExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	err = exp.Shutdown(ctx)
	assert.NoError(t, err)
}

func TestCreateGRPCTraceExporter_WithTLS(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4317",
		tlsConf:     &tls.Config{InsecureSkipVerify: true},
		compression: false,
		retry:       false,
	}

	// This will fail to connect but should create the exporter without error
	exp, err := createGRPCTraceExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateHTTPTraceExporter(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4318",
		insecure:    true,
		compression: true,
		retry:       true,
		headers:     map[string]string{"test-header": "test-value"},
	}

	exp, err := createHTTPTraceExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	err = exp.Shutdown(ctx)
	assert.NoError(t, err)
}

func TestCreateHTTPTraceExporter_WithTLS(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4318",
		tlsConf:     &tls.Config{InsecureSkipVerify: true},
		compression: false,
		retry:       false,
	}

	exp, err := createHTTPTraceExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateTraceExporter_HTTP(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		protocol:    ProtocolHTTP,
		endpoint:    "localhost:4318",
		insecure:    true,
		compression: true,
		retry:       true,
	}

	exp, err := createTraceExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateTraceExporter_GRPC(t *testing.T) {
	endpoint, cleanup := startMockOTLPServer(t)
	defer cleanup()

	ctx := context.Background()
	conf := &config{
		protocol:    ProtocolGRPC,
		endpoint:    endpoint,
		insecure:    true,
		compression: true,
		retry:       true,
	}

	exp, err := createTraceExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateGRPCMetricExporter(t *testing.T) {
	endpoint, cleanup := startMockOTLPServer(t)
	defer cleanup()

	ctx := context.Background()
	conf := &config{
		endpoint:    endpoint,
		insecure:    true,
		compression: true,
		retry:       true,
		headers:     map[string]string{"test-header": "test-value"},
	}

	exp, err := createGRPCMetricExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	err = exp.Shutdown(ctx)
	assert.NoError(t, err)
}

func TestCreateGRPCMetricExporter_WithTLS(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4317",
		tlsConf:     &tls.Config{InsecureSkipVerify: true},
		compression: false,
		retry:       false,
	}

	exp, err := createGRPCMetricExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateHTTPMetricExporter(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4318",
		insecure:    true,
		compression: true,
		retry:       true,
		headers:     map[string]string{"test-header": "test-value"},
	}

	exp, err := createHTTPMetricExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	err = exp.Shutdown(ctx)
	assert.NoError(t, err)
}

func TestCreateHTTPMetricExporter_WithTLS(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4318",
		tlsConf:     &tls.Config{InsecureSkipVerify: true},
		compression: false,
		retry:       false,
	}

	exp, err := createHTTPMetricExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateMetricExporter_HTTP(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		protocol:    ProtocolHTTP,
		endpoint:    "localhost:4318",
		insecure:    true,
		compression: true,
		retry:       true,
	}

	exp, err := createMetricExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateMetricExporter_GRPC(t *testing.T) {
	endpoint, cleanup := startMockOTLPServer(t)
	defer cleanup()

	ctx := context.Background()
	conf := &config{
		protocol:    ProtocolGRPC,
		endpoint:    endpoint,
		insecure:    true,
		compression: true,
		retry:       true,
	}

	exp, err := createMetricExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateGRPCLogExporter(t *testing.T) {
	endpoint, cleanup := startMockOTLPServer(t)
	defer cleanup()

	ctx := context.Background()
	conf := &config{
		endpoint:    endpoint,
		insecure:    true,
		compression: true,
		retry:       true,
		headers:     map[string]string{"test-header": "test-value"},
	}

	exp, err := createGRPCLogExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	err = exp.Shutdown(ctx)
	assert.NoError(t, err)
}

func TestCreateGRPCLogExporter_WithTLS(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4317",
		tlsConf:     &tls.Config{InsecureSkipVerify: true},
		compression: false,
		retry:       false,
	}

	exp, err := createGRPCLogExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateHTTPLogExporter(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4318",
		insecure:    true,
		compression: true,
		retry:       true,
		headers:     map[string]string{"test-header": "test-value"},
	}

	exp, err := createHTTPLogExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	err = exp.Shutdown(ctx)
	assert.NoError(t, err)
}

func TestCreateHTTPLogExporter_WithTLS(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		endpoint:    "localhost:4318",
		tlsConf:     &tls.Config{InsecureSkipVerify: true},
		compression: false,
		retry:       false,
	}

	exp, err := createHTTPLogExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateLogExporter_HTTP(t *testing.T) {
	ctx := context.Background()
	conf := &config{
		protocol:    ProtocolHTTP,
		endpoint:    "localhost:4318",
		insecure:    true,
		compression: true,
		retry:       true,
	}

	exp, err := createLogExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

func TestCreateLogExporter_GRPC(t *testing.T) {
	endpoint, cleanup := startMockOTLPServer(t)
	defer cleanup()

	ctx := context.Background()
	conf := &config{
		protocol:    ProtocolGRPC,
		endpoint:    endpoint,
		insecure:    true,
		compression: true,
		retry:       true,
	}

	exp, err := createLogExporter(ctx, conf)
	require.NoError(t, err)
	assert.NotNil(t, exp)

	_ = exp.Shutdown(ctx)
}

// Integration test that configures all signals with an endpoint
func TestConfigureOpentelemetry_WithEndpoint(t *testing.T) {
	endpoint, cleanup := startMockOTLPServer(t)
	defer cleanup()

	resetGlobalState(t)

	ConfigureOpentelemetry(
		WithServiceName("integration-test-service"),
		WithServiceVersion("1.0.0"),
		WithEndpoint(endpoint),
		WithInsecure(),
		WithCompression(true),
		WithRetry(true),
		WithMetricsEnabled(true),
		WithLoggingEnabled(true),
		WithRuntimeMetrics(false), // Disable to speed up test
	)

	defer func() {
		ctx := context.Background()
		err := Shutdown(ctx)
		assert.NoError(t, err)
		resetGlobalState(t)
	}()

	// Verify all providers are configured
	assert.NotNil(t, TracerProvider())
	assert.NotNil(t, MeterProvider())
	assert.NotNil(t, LoggerProvider())
}

// resetGlobalState is defined in otelx_test.go but we need a local reference
// for tests in this file that don't import it
func init() {
	// Ensure grpc uses insecure credentials for tests
	_ = insecure.NewCredentials()
}
