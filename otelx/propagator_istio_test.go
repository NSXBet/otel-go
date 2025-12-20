package otelx

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/propagation"
)

// mapCarrier is a simple TextMapCarrier for testing.
type mapCarrier map[string]string

var _ propagation.TextMapCarrier = mapCarrier{}

func (c mapCarrier) Get(key string) string {
	return c[key]
}

func (c mapCarrier) Set(key, value string) {
	c[key] = value
}

func (c mapCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	return keys
}

func TestIstioPropagator_Fields(t *testing.T) {
	prop := NewIstioPropagator()
	fields := prop.Fields()

	require.Len(t, fields, 1)
	assert.Equal(t, RequestIDHeader, fields[0])
}

func TestIstioPropagator_Inject(t *testing.T) {
	tests := []struct {
		name       string
		requestID  string
		wantHeader string
	}{
		{
			name:       "injects request ID",
			requestID:  "test-request-id-123",
			wantHeader: "test-request-id-123",
		},
		{
			name:       "does not inject empty request ID",
			requestID:  "",
			wantHeader: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prop := NewIstioPropagator()
			carrier := mapCarrier{}

			ctx := context.Background()
			if tt.requestID != "" {
				ctx = ContextWithRequestID(ctx, tt.requestID)
			}

			prop.Inject(ctx, carrier)

			assert.Equal(t, tt.wantHeader, carrier.Get(RequestIDHeader))
		})
	}
}

func TestIstioPropagator_Extract(t *testing.T) {
	tests := []struct {
		name          string
		headerValue   string
		wantRequestID string
	}{
		{
			name:          "extracts request ID",
			headerValue:   "extracted-request-id-456",
			wantRequestID: "extracted-request-id-456",
		},
		{
			name:          "handles missing header",
			headerValue:   "",
			wantRequestID: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prop := NewIstioPropagator()
			carrier := mapCarrier{}
			if tt.headerValue != "" {
				carrier[RequestIDHeader] = tt.headerValue
			}

			ctx := prop.Extract(context.Background(), carrier)

			assert.Equal(t, tt.wantRequestID, RequestIDFromContext(ctx))
		})
	}
}

func TestIstioPropagator_Roundtrip(t *testing.T) {
	prop := NewIstioPropagator()
	originalRequestID := "roundtrip-request-id-789"

	// Create context with request ID
	ctx := ContextWithRequestID(context.Background(), originalRequestID)

	// Inject into carrier
	carrier := mapCarrier{}
	prop.Inject(ctx, carrier)

	// Extract from carrier into new context
	newCtx := prop.Extract(context.Background(), carrier)

	// Verify request ID is preserved
	assert.Equal(t, originalRequestID, RequestIDFromContext(newCtx))
}

func TestRequestIDFromContext(t *testing.T) {
	tests := []struct {
		name          string
		ctx           context.Context
		wantRequestID string
	}{
		{
			name:          "returns empty for nil context",
			ctx:           nil,
			wantRequestID: "",
		},
		{
			name:          "returns empty for context without request ID",
			ctx:           context.Background(),
			wantRequestID: "",
		},
		{
			name:          "returns request ID from context",
			ctx:           ContextWithRequestID(context.Background(), "my-request-id"),
			wantRequestID: "my-request-id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantRequestID, RequestIDFromContext(tt.ctx))
		})
	}
}

func TestContextWithRequestID(t *testing.T) {
	ctx := context.Background()
	requestID := "new-request-id"

	newCtx := ContextWithRequestID(ctx, requestID)

	// Original context should be unchanged
	assert.Empty(t, RequestIDFromContext(ctx))

	// New context should have the request ID
	assert.Equal(t, requestID, RequestIDFromContext(newCtx))
}

func TestWithIstioPropagation(t *testing.T) {
	tests := []struct {
		name    string
		enabled bool
	}{
		{
			name:    "enables istio propagation",
			enabled: true,
		},
		{
			name:    "disables istio propagation",
			enabled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := &config{}
			opt := WithIstioPropagation(tt.enabled)
			opt.apply(conf)

			assert.Equal(t, tt.enabled, conf.istioPropagation)
		})
	}
}

func TestNewConfig_IstioPropagationDefault(t *testing.T) {
	conf := newConfig(nil)
	assert.True(t, conf.istioPropagation, "istioPropagation should be enabled by default")
}
