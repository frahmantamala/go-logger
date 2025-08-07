# Go Logger

A fast, structured, and flexible logging library for Go applications.

## Features

- **High Performance**: Minimal memory allocations and fast execution
- **Multiple Log Levels**: DEBUG, INFO, WARN, ERROR, FATAL, PANIC
- **Structured Logging**: Support for key-value pairs
- **Multiple Formatters**: Text (with colors) and JSON output
- **Flexible Output**: Write to any io.Writer (stdout, files, etc.)
- **Context Support**: Context-aware logging
- **Thread-Safe**: Safe for concurrent use
- **Method Chaining**: Fluent API for easy use
- **HTTP Middleware**: Request/response logging with configurable options
- **Sensitive Data Masking**: Automatic masking of passwords, tokens, emails, etc.
- **Request Tracing**: Built-in request ID tracking and correlation

## Installation

```bash
go get github.com/frahmantamala/go-logger
```

## Quick Start

```go
package main

import (
    "log/slog"
    "github.com/frahmantamala/go-logger"
)

func main() {
    log := logger.New()
    
    // Basic logging
    log.Info("Hello, World!")
    log.Error("Something went wrong", "error", err)
    
    // Structured logging
    log.WithField("user_id", 12345).Info("User logged in")
    
    // Multiple fields
    log.WithFields(map[string]interface{}{
        "service": "auth",
        "version": "1.0.0",
    }).Info("Service started")
    
    // With trace ID
    log.WithTraceID("trace-123").Info("Processing request")
}
```

## Usage Examples

### Basic Logging

```go
log := logger.New()

log.Debug("Debug message")
log.Info("Info message") 
log.Warn("Warning message")
log.Error("Error message")

// Formatted messages
log.Infof("User %s has %d points", username, points)
```

### Log Levels

```go
log := logger.New()

// Set minimum log level
log.SetLevel(slog.LevelDebug) // Will show DEBUG and above
log.SetLevel(slog.LevelWarn)  // Will show WARN, ERROR only

// Available levels:
// slog.LevelDebug
// slog.LevelInfo  (default)
// slog.LevelWarn
// slog.LevelError
```

### Structured Logging

```go
log := logger.New()

// Single field
log.WithField("user_id", 12345).Info("User action")

// Multiple fields
log.WithFields(map[string]interface{}{
    "user_id":   12345,
    "action":    "login",
    "timestamp": time.Now(),
}).Info("User logged in")

// Method chaining
log.WithField("service", "api").
    WithField("endpoint", "/users").
    WithField("method", "GET").
    Info("API request")
```

### Context Support

```go
ctx := context.WithValue(context.Background(), "request_id", "req-123")

log.WithContext(ctx).
    WithField("user_id", 12345).
    Info("Processing request")
```

### Output Formatters

#### Text Output (Default)

```go
log := logger.New()
// Text output is default
log.WithField("user_id", 12345).Info("User logged in")

// Output: time=2024-01-15T10:30:00Z level=INFO msg="User logged in" user_id=12345
```

#### JSON Output

```go
log := logger.New()
log.SetJSONOutput(os.Stdout)
log.WithField("user_id", 12345).Info("User logged in")

// Output: {"time":"2024-01-15T10:30:00Z","level":"INFO","msg":"User logged in","user_id":12345}
```

### Custom Output

```go
// Log to a file
file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
if err == nil {
    log.SetOutput(file)
    defer file.Close()
}

// Log to multiple destinations
multiWriter := io.MultiWriter(os.Stdout, file)
log.SetOutput(multiWriter)

// Log to stderr
log.SetOutput(os.Stderr)
```

## HTTP Middleware

The logger includes HTTP middleware for automatic request/response logging:

```go
package main

import (
    "net/http"
    "github.com/frahmantamala/go-logger"
)

func main() {
    log := logger.New()
    log.SetFormatter(&logger.JSONFormatter{})
    
    // Configure HTTP logging
    httpConfig := &logger.SlogHTTPConfig{
        LogRequestBody:  true,
        LogResponseBody: true,
        MaxBodySize:     1024 * 10, // 10KB
        SkipPaths:       []string{"/health", "/metrics"},
        IncludeTraceID:  true,
    }
    
    mux := http.NewServeMux()
    mux.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
        // Your handler code
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(`{"message": "success"}`))
    })
    
    // Wrap with logging middleware
    handler := logger.SlogHTTPMiddleware(log, httpConfig)(mux)
    
    http.ListenAndServe(":8080", handler)
}
```

### Request-specific Logging

Create loggers for specific requests with automatic context:

```go
func userHandler(w http.ResponseWriter, r *http.Request) {
    // Create request-specific logger with automatic fields
    reqLog := log.RequestLogger(r.Context(), r.Method, r.URL.Path, r.UserAgent(), getClientIP(r))
    
    reqLog.Info("Processing user request")
    
    // All subsequent logs will include request context
    reqLog.WithField("user_id", 123).Info("User found")
}
```

## Sensitive Data Masking

Automatically mask sensitive information in logs:

```go
log := logger.New()

// Basic masking with default config
sensitiveData := map[string]interface{}{
    "username": "john_doe",
    "password": "secret123",    // Will be masked
    "email":    "user@example.com", // Will be masked  
    "api_key":  "key123",       // Will be masked
}

log.LogWithMasking(slog.LevelInfo, "User data", sensitiveData)
// Output: ... username=john_doe password=******** email=******** api_key=********

// Custom masking configuration
customConfig := &logger.MaskConfig{
    SensitiveFields: []string{"custom_secret", "internal_token"},
    MaskChar:        "X",
    MaskLength:      6,
}

// Set custom mask config when creating logger
log := logger.NewWithHandler(logger.NewMaskingHandler(slog.NewJSONHandler(os.Stdout, nil), customConfig))

// Automatic pattern-based masking
text := "My email is john@example.com and SSN is 123-45-6789"
masked := log.MaskSensitiveData(text)
// Output: "My email is ***@***.*** and SSN is ***-**-****"
```

### Default Sensitive Fields

The following fields are automatically masked:
- `password`, `pwd`, `secret`, `token`, `key`
- `authorization`, `auth`, `credential`
- `email`, `phone`, `ssn`, `credit_card`
- `card_number`, `cvv`, `pin`, `api_key`
- `access_token`, `refresh_token`, `private_key`

### Pattern-based Masking

Automatic detection and masking of:
- **Email addresses**: `user@example.com` → `***@***.***`
- **Credit card numbers**: `1234 5678 9012 3456` → `****-****-****-****`
- **SSN format**: `123-45-6789` → `***-**-****`

## Advanced Usage

### Custom HTTP Configuration

```go
httpConfig := &logger.SlogHTTPConfig{
    LogRequestBody:   true,
    LogResponseBody:  true,
    MaxBodySize:      1024 * 5, // 5KB limit
    SkipPaths:        []string{"/health", "/ping"},
    SkipUserAgents:   []string{"kube-probe", "Prometheus"},
    SensitiveHeaders: []string{"authorization", "x-api-key"},
    IncludeTraceID:   true,
}
```

### Struct Masking

```go
type User struct {
    Name     string `json:"name"`
    Email    string `json:"email"`    // Will be masked
    Password string `json:"password"` // Will be masked
}

user := User{Name: "John", Email: "john@example.com", Password: "secret"}
log.LogWithMasking(slog.LevelInfo, "User created", user)
```

## API Reference

### Logger Interface

```go
type Logger interface {
    // Basic logging methods
    Debug(msg string)
    Info(msg string)
    Warn(msg string)
    Error(msg string)
    Fatal(msg string) // Calls os.Exit(1)
    Panic(msg string) // Calls panic()
    
    // Formatted logging methods
    Debugf(format string, args ...interface{})
    Infof(format string, args ...interface{})
    Warnf(format string, args ...interface{})
    Errorf(format string, args ...interface{})
    Fatalf(format string, args ...interface{})
    Panicf(format string, args ...interface{})
    
    // Structured logging
    WithField(key string, value interface{}) Logger
    WithFields(fields Fields) Logger
    WithContext(ctx context.Context) Logger
    
    // Configuration
    SetLevel(level Level)
    SetOutput(writer io.Writer)
}
```

### Types

```go
type Level int

const (
    DEBUG Level = iota
    INFO
    WARN
    ERROR
    FATAL
    PANIC
)

type Fields map[string]interface{}
```

## Performance

The logger is designed for high performance with minimal allocations:

```bash
go test -bench=.
```

## Testing

Run the test suite:

```bash
go test ./...
```

Run with coverage:

```bash
go test -cover ./...
```

## Examples

Check the `example/` directory for complete usage examples:

```bash
# Basic logger example
cd example
go run main.go

# HTTP middleware example with sensitive data masking
go run http_example.go
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for your changes
4. Run `go test ./...` to ensure tests pass
5. Submit a pull request

## License

MIT License - see LICENSE file for details.

## Acknowledgments

Inspired by popular logging libraries like logrus and zap, designed for simplicity and performance.