package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/frahmantamala/go-logger"
)

func main() {
	// Create a new slog-based logger
	log := logger.New()

	// Basic logging
	log.Info("Application started")

	// Set log level to see debug messages
	log.SetLevel(slog.LevelDebug)
	log.Debug("Now debug messages are visible")

	// Structured logging with fields
	log.WithField("user_id", 12345).
		WithField("action", "login").
		Info("User action performed")

	// Multiple fields at once
	log.WithFields(map[string]interface{}{
		"service": "auth",
		"version": "2.0.0",
		"env":     "production",
	}).Info("Service information")

	// Trace ID logging
	traceID := "trace-12345-abc"
	tracedLogger := log.WithTraceID(traceID)
	tracedLogger.Info("Processing with trace ID")

	// Context-aware logging with automatic trace ID generation
	ctx := context.Background()
	contextLogger := log.WithContext(ctx)
	contextLogger.Info("Generated new trace ID from context")

	// Context with existing trace ID
	ctx = logger.SetTraceIDInContext(context.Background(), "existing-trace-789")
	contextLogger = log.WithContext(ctx)
	contextLogger.Info("Using existing trace ID from context")

	// Context-aware logging methods
	log.InfoContext(ctx, "Context-aware info message",
		"key1", "value1",
		"key2", "value2")

	log.WarnContext(ctx, "Context-aware warning",
		"warning_type", "rate_limit",
		"current_rate", 150)

	// Different log levels with context
	log.DebugContext(ctx, "Debug with context", "debug_info", "detailed")
	log.ErrorContext(ctx, "Error with context", "error_code", 500)

	// JSON output
	log.SetJSONOutput(os.Stdout)
	log.WithField("format", "json").
		WithTraceID("json-trace-456").
		Info("Now using JSON format with trace ID")

	// Sensitive data masking
	sensitiveData := map[string]interface{}{
		"username": "john_doe",
		"password": "secret123",    // Will be masked
		"email":    "user@example.com", // Will be masked
		"api_key":  "key123",       // Will be masked
		"balance":  1000.50,        // Won't be masked
	}

	log.LogWithMasking(slog.LevelInfo, "User login data", sensitiveData)

	// Structured logging with automatic masking
	log.WithFields(map[string]interface{}{
		"user":      "alice",
		"password":  "secretpass",  // Will be masked
		"token":     "abc123xyz",   // Will be masked
		"timestamp": "2024-01-15T10:30:00Z",
	}).Info("Login attempt with automatic field masking")

	// Advanced usage: Get underlying slog.Logger for direct use
	slogLogger := log.GetSlogLogger()
	slogLogger.Info("Direct slog usage",
		"direct", true,
		"timestamp", "2024-01-15")

	// Request-scoped logger simulation
	ctx = context.Background()
	reqLogger := log.RequestLogger(ctx, "GET", "/api/users", "MyApp/1.0", "192.168.1.100")
	
	reqLogger.Info("API request started")
	reqLogger.WithField("user_count", 42).Info("Fetched users")
	reqLogger.Warn("Rate limit warning", "remaining", 10)

	// Chain multiple operations
	log.WithTraceID("chain-trace-123").
		WithField("operation", "data_processing").
		WithField("batch_size", 500).
		Info("Starting batch processing")

	// File output example
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		log.SetOutput(file)
		log.WithTraceID("file-trace-789").Info("This message goes to the file")
		file.Close()

		// Back to stdout
		log.SetOutput(os.Stdout)
	}

	log.Info("Application finished")
}