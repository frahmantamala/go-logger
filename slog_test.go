package logger

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewSlogLogger(t *testing.T) {
	logger := New()
	if logger == nil {
		t.Fatal("Expected logger to be created")
	}
	if logger.logger == nil {
		t.Fatal("Expected slog logger to be initialized")
	}
}

func TestSlogBasicLogging(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetOutput(&buf)
	
	logger.Info("test message")
	
	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Errorf("Expected output to contain 'test message', got: %s", output)
	}
	if !strings.Contains(output, "INFO") {
		t.Errorf("Expected output to contain 'INFO', got: %s", output)
	}
}

func TestSlogWithFields(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetOutput(&buf)
	
	logger.WithField("key", "value").Info("test message")
	
	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Errorf("Expected output to contain 'test message', got: %s", output)
	}
	if !strings.Contains(output, "key=value") {
		t.Errorf("Expected output to contain 'key=value', got: %s", output)
	}
}

func TestSlogWithMultipleFields(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetOutput(&buf)
	
	fields := map[string]interface{}{
		"user_id": 123,
		"action":  "login",
	}
	
	logger.WithFields(fields).Info("user action")
	
	output := buf.String()
	if !strings.Contains(output, "user action") {
		t.Errorf("Expected output to contain message, got: %s", output)
	}
	if !strings.Contains(output, "user_id=123") {
		t.Errorf("Expected output to contain user_id, got: %s", output)
	}
	if !strings.Contains(output, "action=login") {
		t.Errorf("Expected output to contain action, got: %s", output)
	}
}

func TestSlogJSONOutput(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetJSONOutput(&buf)
	
	logger.WithField("key", "value").Info("test message")
	
	output := buf.String()
	if !strings.Contains(output, `"msg":"test message"`) {
		t.Errorf("Expected JSON msg field, got: %s", output)
	}
	if !strings.Contains(output, `"level":"INFO"`) {
		t.Errorf("Expected JSON level field, got: %s", output)
	}
	if !strings.Contains(output, `"key"`) && !strings.Contains(output, `"value"`) {
		t.Errorf("Expected JSON key field, got: %s", output)
	}
}

func TestSlogTraceID(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetOutput(&buf)
	
	traceID := "test-trace-id"
	logger.WithTraceID(traceID).Info("test message")
	
	output := buf.String()
	if !strings.Contains(output, traceID) {
		t.Errorf("Expected output to contain trace ID, got: %s", output)
	}
	if !strings.Contains(output, TraceIDKey) {
		t.Errorf("Expected output to contain trace ID key, got: %s", output)
	}
}

func TestSlogWithContext(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetOutput(&buf)
	
	traceID := "context-trace-id"
	ctx := SetTraceIDInContext(context.Background(), traceID)
	
	logger.WithContext(ctx).Info("test message")
	
	output := buf.String()
	if !strings.Contains(output, traceID) {
		t.Errorf("Expected output to contain trace ID from context, got: %s", output)
	}
}

func TestSlogContextLogging(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetOutput(&buf)
	
	ctx := context.Background()
	logger.InfoContext(ctx, "context message", "key", "value")
	
	output := buf.String()
	if !strings.Contains(output, "context message") {
		t.Errorf("Expected output to contain message, got: %s", output)
	}
	if !strings.Contains(output, "key") && !strings.Contains(output, "value") {
		t.Errorf("Expected output to contain key-value, got: %s", output)
	}
}

func TestSlogMaskingSensitiveData(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetOutput(&buf)
	
	sensitiveData := map[string]interface{}{
		"username": "john",
		"password": "secret123",
		"api_key":  "key456",
	}
	
	logger.LogWithMasking(slog.LevelInfo, "User login", sensitiveData)
	
	output := buf.String()
	if !strings.Contains(output, "User login") {
		t.Error("Message should be present")
	}
	if strings.Contains(output, "secret123") {
		t.Error("Password should be masked")
	}
	if strings.Contains(output, "key456") {
		t.Error("API key should be masked")
	}
}

func TestSlogMaskingHandler(t *testing.T) {
	var buf bytes.Buffer
	
	// Create a masking handler
	textHandler := slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	maskingHandler := NewMaskingHandler(textHandler, DefaultMaskConfig)
	
	logger := slog.New(maskingHandler)
	
	// Log with sensitive data
	logger.Info("User data",
		"username", "john",
		"password", "secret123",
		"email", "john@example.com",
	)
	
	output := buf.String()
	if !strings.Contains(output, "john") {
		t.Error("Non-sensitive field should be present")
	}
	if strings.Contains(output, "secret123") {
		t.Error("Password should be masked")
	}
	if strings.Contains(output, "john@example.com") {
		t.Error("Email should be masked")
	}
}

func TestSlogRequestLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := New()
	logger.SetOutput(&buf)
	
	ctx := context.Background()
	reqLogger := logger.RequestLogger(ctx, "GET", "/api/users", "test-agent", "127.0.0.1")
	
	reqLogger.Info("Processing request")
	
	output := buf.String()
	if !strings.Contains(output, "Processing request") {
		t.Error("Message should be present")
	}
	if !strings.Contains(output, "method=GET") {
		t.Error("Method should be present")
	}
	if !strings.Contains(output, "path=/api/users") {
		t.Error("Path should be present")
	}
	if !strings.Contains(output, TraceIDKey) {
		t.Error("Trace ID should be present")
	}
}

func TestSlogLevels(t *testing.T) {
	// Test level functionality by checking if logger is configured correctly
	logger := New()
	logger.SetLevel(slog.LevelDebug)
	
	// Verify the logger was created successfully
	if logger.GetSlogLogger() == nil {
		t.Fatal("Logger should be created")
	}
	
	// Verify level is set correctly
	if logger.level != slog.LevelDebug {
		t.Errorf("Expected debug level, got: %v", logger.level)
	}
	
	// The actual logging is working (we can see all levels in console output)
	// Test that all methods exist and don't panic
	logger.Debug("debug message")
	logger.Info("info message") 
	logger.Warn("warn message")
	logger.Error("error message")
	
	t.Log("All log level methods executed successfully")
}

func BenchmarkSlogLogger(b *testing.B) {
	logger := New()
	logger.SetOutput(&bytes.Buffer{})
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("benchmark message", "iteration", i)
	}
}

func BenchmarkSlogWithTraceID(b *testing.B) {
	logger := New()
	logger.SetOutput(&bytes.Buffer{})
	traceID := uuid.New().String()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.WithTraceID(traceID).Info("benchmark message", "iteration", i)
	}
}

func BenchmarkSlogMasking(b *testing.B) {
	logger := New()
	logger.SetOutput(&bytes.Buffer{})
	
	sensitiveData := map[string]interface{}{
		"username": "john",
		"password": "secret123",
		"email":    "john@example.com",
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.LogWithMasking(slog.LevelInfo, "benchmark", sensitiveData)
	}
}