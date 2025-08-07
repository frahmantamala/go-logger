package logger

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestSetTraceIDInContext(t *testing.T) {
	ctx := context.Background()
	traceID := "test-trace-id"
	
	ctx = SetTraceIDInContext(ctx, traceID)
	
	retrievedID := GetTraceIDFromContext(ctx)
	if retrievedID != traceID {
		t.Errorf("Expected trace ID %s, got %s", traceID, retrievedID)
	}
}

func TestGetTraceIDFromContext(t *testing.T) {
	ctx := context.Background()
	
	// Test with no trace ID
	traceID := GetTraceIDFromContext(ctx)
	if traceID != "" {
		t.Errorf("Expected empty trace ID, got %s", traceID)
	}
	
	// Test with trace ID
	expectedID := "test-trace-id"
	ctx = SetTraceIDInContext(ctx, expectedID)
	traceID = GetTraceIDFromContext(ctx)
	if traceID != expectedID {
		t.Errorf("Expected trace ID %s, got %s", expectedID, traceID)
	}
}

func TestGenerateTraceID(t *testing.T) {
	traceID := GenerateTraceID()
	
	if traceID == "" {
		t.Error("Expected non-empty trace ID")
	}
	
	// Should be valid UUID format
	_, err := uuid.Parse(traceID)
	if err != nil {
		t.Errorf("Expected valid UUID, got error: %v", err)
	}
}

func TestTraceIDFromRequest(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		value    string
		expected string
	}{
		{
			name:     "X-Trace-Id header",
			header:   "X-Trace-Id",
			value:    "trace-123",
			expected: "trace-123",
		},
		{
			name:     "X-Request-Id header",
			header:   "X-Request-Id",
			value:    "req-456",
			expected: "req-456",
		},
		{
			name:     "X-Correlation-Id header",
			header:   "X-Correlation-Id",
			value:    "corr-789",
			expected: "corr-789",
		},
		{
			name:     "No header - generate new",
			header:   "",
			value:    "",
			expected: "", // Will be generated
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			
			if tt.header != "" {
				req.Header.Set(tt.header, tt.value)
			}
			
			traceID := TraceIDFromRequest(req)
			
			if tt.expected != "" {
				if traceID != tt.expected {
					t.Errorf("Expected trace ID %s, got %s", tt.expected, traceID)
				}
			} else {
				// Should generate a new UUID
				if traceID == "" {
					t.Error("Expected generated trace ID")
				}
				_, err := uuid.Parse(traceID)
				if err != nil {
					t.Errorf("Expected valid UUID, got error: %v", err)
				}
			}
		})
	}
}

func TestSetTraceIDInResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	traceID := "response-trace-123"
	
	SetTraceIDInResponse(rec, traceID)
	
	headerValue := rec.Header().Get("X-Trace-Id")
	if headerValue != traceID {
		t.Errorf("Expected trace ID in response header: %s, got: %s", traceID, headerValue)
	}
}

func TestWithTraceID(t *testing.T) {
	ctx := context.Background()
	traceID := "with-trace-123"
	
	newCtx := WithTraceID(ctx, traceID)
	
	retrievedID := GetTraceIDFromContext(newCtx)
	if retrievedID != traceID {
		t.Errorf("Expected trace ID %s, got %s", traceID, retrievedID)
	}
}

func TestWithTraceIDEmpty(t *testing.T) {
	ctx := context.Background()
	
	newCtx := WithTraceID(ctx, "")
	
	retrievedID := GetTraceIDFromContext(newCtx)
	if retrievedID == "" {
		t.Error("Expected generated trace ID when empty string provided")
	}
	
	_, err := uuid.Parse(retrievedID)
	if err != nil {
		t.Errorf("Expected valid UUID, got error: %v", err)
	}
}

func TestEnsureTraceID(t *testing.T) {
	// Test with existing trace ID
	existingID := "existing-trace-123"
	ctx := SetTraceIDInContext(context.Background(), existingID)
	
	newCtx, traceID := EnsureTraceID(ctx)
	
	if traceID != existingID {
		t.Errorf("Expected existing trace ID %s, got %s", existingID, traceID)
	}
	
	retrievedID := GetTraceIDFromContext(newCtx)
	if retrievedID != existingID {
		t.Errorf("Expected trace ID in context %s, got %s", existingID, retrievedID)
	}
	
	// Test without existing trace ID
	emptyCtx := context.Background()
	newCtx, traceID = EnsureTraceID(emptyCtx)
	
	if traceID == "" {
		t.Error("Expected generated trace ID")
	}
	
	_, err := uuid.Parse(traceID)
	if err != nil {
		t.Errorf("Expected valid UUID, got error: %v", err)
	}
	
	retrievedID = GetTraceIDFromContext(newCtx)
	if retrievedID != traceID {
		t.Errorf("Expected trace ID in context %s, got %s", traceID, retrievedID)
	}
}

func TestTraceMiddleware(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if trace ID is in context
		traceID := GetTraceIDFromContext(r.Context())
		if traceID == "" {
			t.Error("Expected trace ID in request context")
		}
		
		w.WriteHeader(http.StatusOK)
	})
	
	middleware := TraceMiddleware(handler)
	
	// Test with existing trace ID header
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Trace-Id", "existing-trace-123")
	rec := httptest.NewRecorder()
	
	middleware.ServeHTTP(rec, req)
	
	// Check if trace ID is in response header
	responseTraceID := rec.Header().Get("X-Trace-Id")
	if responseTraceID != "existing-trace-123" {
		t.Errorf("Expected trace ID in response: existing-trace-123, got: %s", responseTraceID)
	}
	
	// Test without existing trace ID
	req = httptest.NewRequest("GET", "/", nil)
	rec = httptest.NewRecorder()
	
	middleware.ServeHTTP(rec, req)
	
	responseTraceID = rec.Header().Get("X-Trace-Id")
	if responseTraceID == "" {
		t.Error("Expected generated trace ID in response header")
	}
	
	_, err := uuid.Parse(responseTraceID)
	if err != nil {
		t.Errorf("Expected valid UUID in response header, got error: %v", err)
	}
}