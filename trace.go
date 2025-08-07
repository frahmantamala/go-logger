package logger

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type contextKey string

const (
	traceIDContextKey = contextKey("trace_id")
)

// SetTraceIDInContext sets a trace ID in the context
func SetTraceIDInContext(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDContextKey, traceID)
}

// GetTraceIDFromContext retrieves the trace ID from context
func GetTraceIDFromContext(ctx context.Context) string {
	if traceID, ok := ctx.Value(traceIDContextKey).(string); ok {
		return traceID
	}
	return ""
}

// GenerateTraceID generates a new UUID-based trace ID
func GenerateTraceID() string {
	return uuid.New().String()
}

// TraceIDFromRequest extracts or generates a trace ID from HTTP request headers
func TraceIDFromRequest(r *http.Request) string {
	// Try to get trace ID from common headers
	traceHeaders := []string{
		"X-Trace-Id",
		"X-Request-Id", 
		"X-Correlation-Id",
		"Trace-Id",
		"Request-Id",
	}
	
	for _, header := range traceHeaders {
		if traceID := r.Header.Get(header); traceID != "" {
			return traceID
		}
	}
	
	// Generate new trace ID if none found
	return GenerateTraceID()
}

// SetTraceIDInResponse sets the trace ID in response headers
func SetTraceIDInResponse(w http.ResponseWriter, traceID string) {
	w.Header().Set("X-Trace-Id", traceID)
}

// WithTraceID is a convenience function to add trace ID to context
func WithTraceID(ctx context.Context, traceID string) context.Context {
	if traceID == "" {
		traceID = GenerateTraceID()
	}
	return SetTraceIDInContext(ctx, traceID)
}

// EnsureTraceID ensures a context has a trace ID, generating one if needed
func EnsureTraceID(ctx context.Context) (context.Context, string) {
	traceID := GetTraceIDFromContext(ctx)
	if traceID == "" {
		traceID = GenerateTraceID()
		ctx = SetTraceIDInContext(ctx, traceID)
	}
	return ctx, traceID
}

// TraceMiddleware is HTTP middleware that ensures every request has a trace ID
func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get or generate trace ID
		traceID := TraceIDFromRequest(r)
		
		// Set in response header
		SetTraceIDInResponse(w, traceID)
		
		// Add to request context
		ctx := SetTraceIDInContext(r.Context(), traceID)
		r = r.WithContext(ctx)
		
		next.ServeHTTP(w, r)
	})
}