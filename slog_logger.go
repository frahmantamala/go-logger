package logger

import (
	"context"
	"io"
	"log/slog"
	"os"

	"github.com/google/uuid"
)

const (
	TraceIDKey = "trace_id"
)

type Logger struct {
	logger     *slog.Logger
	maskConfig *MaskConfig
	level      slog.Level
}

// New creates a new logger with slog foundation
func New() *Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	
	handler := NewMaskingHandler(slog.NewTextHandler(os.Stdout, opts), DefaultMaskConfig)
	
	return &Logger{
		logger:     slog.New(handler),
		maskConfig: DefaultMaskConfig,
		level:      slog.LevelInfo,
	}
}

// NewWithHandler creates a logger with a custom slog handler
func NewWithHandler(handler slog.Handler) *Logger {
	return &Logger{
		logger:     slog.New(handler),
		maskConfig: DefaultMaskConfig,
		level:      slog.LevelInfo,
	}
}

// SetLevel sets the minimum log level
func (l *Logger) SetLevel(level slog.Level) {
	l.level = level
	opts := &slog.HandlerOptions{Level: level}
	handler := NewMaskingHandler(slog.NewTextHandler(os.Stdout, opts), l.maskConfig)
	l.logger = slog.New(handler)
}

// SetOutput sets the output writer
func (l *Logger) SetOutput(w io.Writer) {
	opts := &slog.HandlerOptions{Level: l.level}
	textHandler := slog.NewTextHandler(w, opts)
	handler := NewMaskingHandler(textHandler, l.maskConfig)
	l.logger = slog.New(handler)
}

// SetJSONOutput configures JSON output
func (l *Logger) SetJSONOutput(w io.Writer) {
	opts := &slog.HandlerOptions{Level: l.level}
	handler := NewMaskingHandler(slog.NewJSONHandler(w, opts), l.maskConfig)
	l.logger = slog.New(handler)
}

// SetMaskConfig sets the masking configuration
func (l *Logger) SetMaskConfig(config *MaskConfig) {
	l.maskConfig = config
}

// WithTraceID creates a logger with a trace ID
func (l *Logger) WithTraceID(traceID string) *Logger {
	if traceID == "" {
		traceID = uuid.New().String()
	}
	
	return &Logger{
		logger:     l.logger.With(TraceIDKey, traceID),
		maskConfig: l.maskConfig,
	}
}

// WithContext creates a logger that extracts trace ID from context
func (l *Logger) WithContext(ctx context.Context) *Logger {
	if traceID := GetTraceIDFromContext(ctx); traceID != "" {
		return l.WithTraceID(traceID)
	}
	
	// Generate new trace ID if not in context
	traceID := uuid.New().String()
	return l.WithTraceID(traceID)
}

// WithField adds a single field to the logger
func (l *Logger) WithField(key string, value interface{}) *Logger {
	return &Logger{
		logger:     l.logger.With(key, value),
		maskConfig: l.maskConfig,
	}
}

// WithFields adds multiple fields to the logger
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	args := make([]interface{}, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}
	
	return &Logger{
		logger:     l.logger.With(args...),
		maskConfig: l.maskConfig,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.logger.Debug(msg, args...)
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...interface{}) {
	l.logger.Info(msg, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.logger.Warn(msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...interface{}) {
	l.logger.Error(msg, args...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, args ...interface{}) {
	l.logger.Error(msg, args...)
	os.Exit(1)
}

// Panic logs a panic message and panics
func (l *Logger) Panic(msg string, args ...interface{}) {
	l.logger.Error(msg, args...)
	panic(msg)
}

// Context-aware logging methods
func (l *Logger) DebugContext(ctx context.Context, msg string, args ...interface{}) {
	l.logger.DebugContext(ctx, msg, args...)
}

func (l *Logger) InfoContext(ctx context.Context, msg string, args ...interface{}) {
	l.logger.InfoContext(ctx, msg, args...)
}

func (l *Logger) WarnContext(ctx context.Context, msg string, args ...interface{}) {
	l.logger.WarnContext(ctx, msg, args...)
}

func (l *Logger) ErrorContext(ctx context.Context, msg string, args ...interface{}) {
	l.logger.ErrorContext(ctx, msg, args...)
}

// LogWithMasking logs with automatic sensitive data masking
func (l *Logger) LogWithMasking(level slog.Level, msg string, data interface{}) {
	maskedData := MaskSensitiveData(data, l.maskConfig)
	
	if fields, ok := maskedData.(map[string]interface{}); ok {
		args := make([]interface{}, 0, len(fields)*2)
		for k, v := range fields {
			args = append(args, k, v)
		}
		l.logger.Log(context.Background(), level, msg, args...)
	} else {
		l.logger.Log(context.Background(), level, msg, "data", maskedData)
	}
}

// MaskSensitiveData masks sensitive information
func (l *Logger) MaskSensitiveData(data interface{}) interface{} {
	return MaskSensitiveData(data, l.maskConfig)
}

// GetSlogLogger returns the underlying slog.Logger for advanced usage
func (l *Logger) GetSlogLogger() *slog.Logger {
	return l.logger
}

// RequestLogger creates a request-scoped logger with trace ID and request metadata
func (l *Logger) RequestLogger(ctx context.Context, method, path, userAgent, remoteIP string) *Logger {
	traceID := GetTraceIDFromContext(ctx)
	if traceID == "" {
		traceID = uuid.New().String()
		ctx = SetTraceIDInContext(ctx, traceID)
	}
	
	return l.WithFields(map[string]interface{}{
		TraceIDKey:   traceID,
		"method":     method,
		"path":       path,
		"user_agent": userAgent,
		"remote_ip":  remoteIP,
	})
}