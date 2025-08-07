package logger

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type SlogHTTPConfig struct {
	LogRequestBody   bool
	LogResponseBody  bool
	MaxBodySize      int64
	SkipPaths        []string
	SkipUserAgents   []string
	SensitiveHeaders []string
	IncludeTraceID   bool
}

var DefaultSlogHTTPConfig = &SlogHTTPConfig{
	LogRequestBody:  true,
	LogResponseBody: true,
	MaxBodySize:     1024 * 10, // 10KB
	SkipPaths: []string{
		"/health",
		"/metrics",
		"/ping",
	},
	SkipUserAgents: []string{
		"kube-probe",
		"Prometheus",
	},
	SensitiveHeaders: []string{
		"authorization", "cookie", "set-cookie", "x-api-key",
		"x-auth-token", "x-access-token", "authentication",
	},
	IncludeTraceID: true,
}

type slogResponseWriter struct {
	http.ResponseWriter
	status int
	size   int
	body   *bytes.Buffer
	config *SlogHTTPConfig
}

func (rw *slogResponseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func (rw *slogResponseWriter) Write(data []byte) (int, error) {
	size, err := rw.ResponseWriter.Write(data)
	rw.size += size

	if rw.config.LogResponseBody && rw.body != nil && rw.body.Len() < int(rw.config.MaxBodySize) {
		rw.body.Write(data)
	}

	return size, err
}

// SlogHTTPMiddleware creates HTTP middleware using slog logger
func SlogHTTPMiddleware(logger *Logger, config ...*SlogHTTPConfig) func(http.Handler) http.Handler {
	cfg := DefaultSlogHTTPConfig
	if len(config) > 0 && config[0] != nil {
		cfg = config[0]
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Skip logging for certain paths
			if shouldSkipPath(r.URL.Path, cfg.SkipPaths) {
				next.ServeHTTP(w, r)
				return
			}

			// Skip logging for certain user agents
			if shouldSkipUserAgent(r.UserAgent(), cfg.SkipUserAgents) {
				next.ServeHTTP(w, r)
				return
			}

			// Ensure trace ID in context
			var traceID string
			ctx := r.Context()
			if cfg.IncludeTraceID {
				ctx, traceID = EnsureTraceID(ctx)
				r = r.WithContext(ctx)
				SetTraceIDInResponse(w, traceID)
			}

			// Create request-scoped logger
			reqLogger := logger.RequestLogger(ctx, r.Method, r.URL.Path, r.UserAgent(), getClientIP(r))

			// Log request
			logSlogRequest(reqLogger, r, cfg)

			// Wrap response writer
			var bodyBuffer *bytes.Buffer
			if cfg.LogResponseBody {
				bodyBuffer = &bytes.Buffer{}
			}

			rw := &slogResponseWriter{
				ResponseWriter: w,
				status:         200,
				body:           bodyBuffer,
				config:         cfg,
			}

			// Process request
			next.ServeHTTP(rw, r)

			// Log response
			duration := time.Since(start)
			logSlogResponse(reqLogger, rw, duration, cfg)
		})
	}
}

func logSlogRequest(logger *Logger, r *http.Request, config *SlogHTTPConfig) {
	args := []interface{}{
		"url", r.URL.String(),
		"query", maskQueryParams(r.URL.RawQuery, DefaultMaskConfig),
		"headers", maskHeaders(r.Header, config.SensitiveHeaders, DefaultMaskConfig),
	}

	// Add request body if configured
	if config.LogRequestBody && r.Body != nil {
		bodyBytes, err := readBody(r.Body, config.MaxBodySize)
		if err == nil {
			r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			if len(bodyBytes) > 0 {
				bodyStr := string(bodyBytes)
				if isJSON(r.Header.Get("Content-Type")) {
					args = append(args, "request_body", maskJSONString(bodyStr, DefaultMaskConfig))
				} else {
					args = append(args, "request_body", maskString(bodyStr, DefaultMaskConfig))
				}
			}
		}
	}

	logger.Info("HTTP Request", args...)
}

func logSlogResponse(logger *Logger, rw *slogResponseWriter, duration time.Duration, config *SlogHTTPConfig) {
	args := []interface{}{
		"status", rw.status,
		"size", rw.size,
		"duration_ms", float64(duration.Nanoseconds()) / 1e6,
	}

	// Add response body if configured and available
	if config.LogResponseBody && rw.body != nil && rw.body.Len() > 0 {
		bodyStr := rw.body.String()
		if isJSON(rw.Header().Get("Content-Type")) {
			args = append(args, "response_body", maskJSONString(bodyStr, DefaultMaskConfig))
		} else {
			args = append(args, "response_body", maskString(bodyStr, DefaultMaskConfig))
		}
	}

	level := getSlogLevelForStatus(rw.status)
	switch level {
	case slog.LevelDebug:
		logger.Debug("HTTP Response", args...)
	case slog.LevelInfo:
		logger.Info("HTTP Response", args...)
	case slog.LevelWarn:
		logger.Warn("HTTP Response", args...)
	case slog.LevelError:
		logger.Error("HTTP Response", args...)
	}
}

func getSlogLevelForStatus(status int) slog.Level {
	switch {
	case status >= 500:
		return slog.LevelError
	case status >= 400:
		return slog.LevelWarn
	case status >= 300:
		return slog.LevelInfo
	default:
		return slog.LevelInfo
	}
}

// HTTPTraceMiddleware combines trace and logging middleware
func HTTPTraceMiddleware(logger *Logger, config ...*SlogHTTPConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		traceMiddleware := TraceMiddleware(next)
		return SlogHTTPMiddleware(logger, config...)(traceMiddleware)
	}
}

// RequestScopedLogger creates a context-aware logger for the request
func RequestScopedLogger(logger *Logger, r *http.Request) (*Logger, context.Context) {
	ctx, traceID := EnsureTraceID(r.Context())

	reqLogger := logger.WithFields(map[string]interface{}{
		TraceIDKey:   traceID,
		"method":     r.Method,
		"path":       r.URL.Path,
		"user_agent": r.UserAgent(),
		"remote_ip":  getClientIP(r),
	})

	return reqLogger, ctx
}

// LogRequestStart logs the start of a request with trace ID
func LogRequestStart(logger *Logger, r *http.Request) {
	traceID := GetTraceIDFromContext(r.Context())

	logger.WithFields(map[string]interface{}{
		TraceIDKey:       traceID,
		"method":         r.Method,
		"path":           r.URL.Path,
		"query":          r.URL.RawQuery,
		"user_agent":     r.UserAgent(),
		"remote_ip":      getClientIP(r),
		"content_length": r.ContentLength,
	}).Info("Request started")
}

// LogRequestEnd logs the end of a request with trace ID and timing
func LogRequestEnd(logger *Logger, r *http.Request, status int, duration time.Duration, size int) {
	traceID := GetTraceIDFromContext(r.Context())

	level := getSlogLevelForStatus(status)
	args := []interface{}{
		TraceIDKey, traceID,
		"method", r.Method,
		"path", r.URL.Path,
		"status", status,
		"duration_ms", float64(duration.Nanoseconds()) / 1e6,
		"size", size,
	}

	switch level {
	case slog.LevelError:
		logger.Error("Request completed", args...)
	case slog.LevelWarn:
		logger.Warn("Request completed", args...)
	default:
		logger.Info("Request completed", args...)
	}
}

// Utility functions moved from old implementation
func shouldSkipPath(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

func shouldSkipUserAgent(userAgent string, skipUserAgents []string) bool {
	for _, skipUA := range skipUserAgents {
		if strings.Contains(userAgent, skipUA) {
			return true
		}
	}
	return false
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}
	
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	
	// Use RemoteAddr
	ip := r.RemoteAddr
	if strings.Contains(ip, ":") {
		ip, _, _ = strings.Cut(ip, ":")
	}
	
	return ip
}

func maskHeaders(headers http.Header, sensitiveHeaders []string, config *MaskConfig) map[string]string {
	result := make(map[string]string)
	
	for name, values := range headers {
		nameLower := strings.ToLower(name)
		isSensitive := false
		
		for _, sensitive := range sensitiveHeaders {
			if strings.Contains(nameLower, strings.ToLower(sensitive)) {
				isSensitive = true
				break
			}
		}
		
		if isSensitive {
			result[name] = strings.Repeat(config.MaskChar, config.MaskLength)
		} else {
			result[name] = strings.Join(values, ", ")
		}
	}
	
	return result
}

func maskQueryParams(rawQuery string, config *MaskConfig) string {
	if rawQuery == "" {
		return ""
	}
	
	return maskString(rawQuery, config)
}

func maskJSONString(jsonStr string, config *MaskConfig) string {
	return maskString(jsonStr, config)
}

func readBody(body io.ReadCloser, maxSize int64) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	
	limited := io.LimitReader(body, maxSize)
	return io.ReadAll(limited)
}

func isJSON(contentType string) bool {
	return strings.Contains(strings.ToLower(contentType), "application/json")
}
