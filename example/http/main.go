package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/frahmantamala/go-logger"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
	APIKey   string `json:"api_key,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type APIResponse struct {
	Status  string      `json:"status"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	TraceID string      `json:"trace_id"`
}

func main() {
	// Create slog-based logger with JSON output for structured logs
	appLogger := logger.New()
	appLogger.SetJSONOutput(os.Stdout)
	appLogger.SetLevel(slog.LevelDebug)

	// Configure HTTP logging with trace IDs
	httpConfig := &logger.SlogHTTPConfig{
		LogRequestBody:  true,
		LogResponseBody: true,
		MaxBodySize:     1024 * 5, // 5KB
		SkipPaths:       []string{"/health", "/metrics"},
		IncludeTraceID:  true, // Enable trace ID tracking
	}

	// Create HTTP router
	mux := http.NewServeMux()

	// Health check endpoint (will be skipped in logs)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// User login endpoint with trace ID and sensitive data masking
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		// Get trace ID from context (set by middleware)
		traceID := logger.GetTraceIDFromContext(r.Context())

		// Create request-scoped logger
		reqLogger, ctx := logger.RequestScopedLogger(appLogger, r)

		var loginReq LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
			reqLogger.Error("Failed to decode request", "error", err.Error())

			response := APIResponse{
				Status:  "error",
				Message: "Invalid request format",
				TraceID: traceID,
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(response)
			return
		}

		// Log the request with automatic sensitive data masking
		appLogger.LogWithMasking(slog.LevelInfo, "Processing login request", loginReq)

		// Simulate database lookup with trace ID
		reqLogger.Debug("Looking up user in database",
			"email_domain", getEmailDomain(loginReq.Email))

		// Simulate authentication
		if loginReq.Email == "admin@example.com" && loginReq.Password == "admin123" {
			user := User{
				ID:     1,
				Name:   "Admin User",
				Email:  loginReq.Email,
				APIKey: "secret-api-key-12345", // This will be masked in logs
			}

			// Log successful authentication with trace ID
			reqLogger.Info("Authentication successful",
				"user_id", user.ID,
				"login_method", "password")

			// Log the response data with masking (API key will be masked)
			reqLogger.Debug("Returning user data")
			appLogger.LogWithMasking(slog.LevelDebug, "User login response", user)

			response := APIResponse{
				Status:  "success",
				Data:    user,
				TraceID: traceID,
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
		} else {
			// Log failed authentication with context
			reqLogger.Warn("Authentication failed",
				"reason", "invalid_credentials",
				"email", maskEmail(loginReq.Email),
				"attempt_from", logger.GetTraceIDFromContext(ctx))

			response := APIResponse{
				Status:  "error",
				Message: "Invalid credentials",
				TraceID: traceID,
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(response)
		}
	})

	// User profile endpoint with advanced trace logging
	mux.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
		traceID := logger.GetTraceIDFromContext(r.Context())
		reqLogger, _ := logger.RequestScopedLogger(appLogger, r)

		// Simulate different processing steps with trace ID
		reqLogger.Debug("Starting profile fetch")

		reqLogger.Debug("Validating permissions")
		time.Sleep(10 * time.Millisecond) // Simulate work

		reqLogger.Debug("Fetching user data")
		time.Sleep(20 * time.Millisecond) // Simulate database query

		// Simulate getting user data
		user := User{
			ID:       1,
			Name:     "Admin User",
			Email:    "admin@example.com",
			Password: "admin123",             // This will be masked in logs
			APIKey:   "secret-api-key-12345", // This will be masked in logs
		}

		reqLogger.Info("Profile fetch completed",
			"user_id", user.ID,
			"fields_count", 4)

		// Log the response with sensitive data masking
		appLogger.LogWithMasking(slog.LevelDebug, "Returning user profile", user)

		response := APIResponse{
			Status:  "success",
			Data:    user,
			TraceID: traceID,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// Error simulation endpoint
	mux.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {
		traceID := logger.GetTraceIDFromContext(r.Context())
		reqLogger, _ := logger.RequestScopedLogger(appLogger, r)

		reqLogger.Error("Simulated error occurred",
			"error_type", "database_connection",
			"retry_count", 3)

		response := APIResponse{
			Status:  "error",
			Message: "Internal server error",
			TraceID: traceID,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(response)
	})

	// Combine trace middleware with HTTP logging middleware
	handler := logger.HTTPTraceMiddleware(appLogger, httpConfig)(mux)

	// Start server with startup logging
	appLogger.WithFields(map[string]interface{}{
		"port":     8080,
		"version":  "2.0.0",
		"features": []string{"trace_id", "masking", "slog"},
	}).Info("Starting HTTP server with slog and trace ID support")

	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		appLogger.Error("Server failed to start", "error", err.Error())
	}
}

// Helper functions
func getEmailDomain(email string) string {
	parts := []rune(email)
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] == '@' {
			return string(parts[i+1:])
		}
	}
	return "unknown"
}

func maskEmail(email string) string {
	if len(email) < 3 {
		return "***"
	}
	parts := []rune(email)
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] == '@' {
			return string(parts[:2]) + "***@" + string(parts[i+1:])
		}
	}
	return email[:2] + "***"
}