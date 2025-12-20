package otelx

import (
	"context"

	"go.opentelemetry.io/otel/propagation"
)

const (
	// RequestIDHeader is the header name for Istio request ID.
	RequestIDHeader = "x-request-id"
)

// requestIDKey is the context key for storing the request ID.
type requestIDKey struct{}

// IstioPropagator propagates the x-request-id header for Istio compatibility.
// It implements the propagation.TextMapPropagator interface.
//
// This propagator only propagates existing request IDs - it does not generate
// new ones. Request ID generation is typically done by the ingress gateway.
type IstioPropagator struct{}

// Compile-time check that IstioPropagator implements TextMapPropagator.
var _ propagation.TextMapPropagator = (*IstioPropagator)(nil)

// NewIstioPropagator creates a new IstioPropagator.
func NewIstioPropagator() *IstioPropagator {
	return &IstioPropagator{}
}

// Inject writes the x-request-id from the context into the carrier.
func (p *IstioPropagator) Inject(ctx context.Context, carrier propagation.TextMapCarrier) {
	requestID := RequestIDFromContext(ctx)
	if requestID != "" {
		carrier.Set(RequestIDHeader, requestID)
	}
}

// Extract reads the x-request-id from the carrier and returns a new context
// containing the request ID.
func (p *IstioPropagator) Extract(ctx context.Context, carrier propagation.TextMapCarrier) context.Context {
	requestID := carrier.Get(RequestIDHeader)
	if requestID == "" {
		return ctx
	}
	return ContextWithRequestID(ctx, requestID)
}

// Fields returns the list of header names this propagator uses.
func (p *IstioPropagator) Fields() []string {
	return []string{RequestIDHeader}
}

// RequestIDFromContext retrieves the x-request-id from the context.
// Returns an empty string if no request ID is present.
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if requestID, ok := ctx.Value(requestIDKey{}).(string); ok {
		return requestID
	}
	return ""
}

// ContextWithRequestID returns a new context with the given request ID.
func ContextWithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, requestID)
}
