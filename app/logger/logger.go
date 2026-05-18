package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"runtime"
	"time"
)

type contextKey string

const (
	RequestIDKey contextKey = "request_id"
	UserIDKey    contextKey = "user_id"
)

var defaultLogger *slog.Logger

// Init initializes the structured logger
func Init(env string, appName string) {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level:     getLogLevel(env),
		AddSource: env != "production",
	}

	if env == "production" {
		// JSON output for production (structured, machine-readable)
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		// Text output for development (human-readable)
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	defaultLogger = slog.New(handler).With(
		slog.String("app", appName),
		slog.String("env", env),
	)

	slog.SetDefault(defaultLogger)
}

// getLogLevel returns the appropriate log level based on environment
func getLogLevel(env string) slog.Level {
	switch env {
	case "production":
		return slog.LevelInfo
	case "development":
		return slog.LevelDebug
	default:
		return slog.LevelInfo
	}
}

// Get returns the default logger
func Get() *slog.Logger {
	if defaultLogger == nil {
		Init("development", "go-api-boilerplate")
	}
	return defaultLogger
}

// WithContext returns a logger enriched with context values (request_id, user_id)
func WithContext(ctx context.Context) *slog.Logger {
	l := Get()

	if reqID, ok := ctx.Value(RequestIDKey).(string); ok && reqID != "" {
		l = l.With(slog.String("request_id", reqID))
	}
	if userID, ok := ctx.Value(UserIDKey).(uint); ok && userID > 0 {
		l = l.With(slog.Uint64("user_id", uint64(userID)))
	}

	return l
}

// Error logs an error with caller information
func Error(ctx context.Context, msg string, err error, attrs ...slog.Attr) {
	l := WithContext(ctx)
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
	}

	// Add caller info
	_, file, line, ok := runtime.Caller(1)
	if ok {
		attrs = append(attrs, slog.String("caller", file), slog.Int("line", line))
	}

	args := make([]any, len(attrs))
	for i, a := range attrs {
		args[i] = a
	}
	l.Error(msg, args...)
}

// Info logs an info message with context
func Info(ctx context.Context, msg string, attrs ...slog.Attr) {
	l := WithContext(ctx)
	args := make([]any, len(attrs))
	for i, a := range attrs {
		args[i] = a
	}
	l.Info(msg, args...)
}

// Debug logs a debug message with context
func Debug(ctx context.Context, msg string, attrs ...slog.Attr) {
	l := WithContext(ctx)
	args := make([]any, len(attrs))
	for i, a := range attrs {
		args[i] = a
	}
	l.Debug(msg, args...)
}

// Warn logs a warning message with context
func Warn(ctx context.Context, msg string, attrs ...slog.Attr) {
	l := WithContext(ctx)
	args := make([]any, len(attrs))
	for i, a := range attrs {
		args[i] = a
	}
	l.Warn(msg, args...)
}

// HTTPRequestLog represents structured HTTP request log data
type HTTPRequestLog struct {
	Method     string
	Path       string
	StatusCode int
	Latency    time.Duration
	ClientIP   string
	UserAgent  string
	RequestID  string
	Error      string
}

// LogHTTPRequest logs an HTTP request in structured format
func LogHTTPRequest(ctx context.Context, req HTTPRequestLog) {
	l := WithContext(ctx)

	attrs := []any{
		slog.String("method", req.Method),
		slog.String("path", req.Path),
		slog.Int("status", req.StatusCode),
		slog.Duration("latency", req.Latency),
		slog.String("client_ip", req.ClientIP),
		slog.String("user_agent", req.UserAgent),
	}

	if req.RequestID != "" {
		attrs = append(attrs, slog.String("request_id", req.RequestID))
	}

	if req.Error != "" {
		attrs = append(attrs, slog.String("error", req.Error))
		l.Error("HTTP Request", attrs...)
		return
	}

	if req.StatusCode >= 500 {
		l.Error("HTTP Request", attrs...)
	} else if req.StatusCode >= 400 {
		l.Warn("HTTP Request", attrs...)
	} else {
		l.Info("HTTP Request", attrs...)
	}
}

// NopWriter discards all writes (useful for suppressing gin's default logger)
type NopWriter struct{}

func (NopWriter) Write(p []byte) (int, error) { return len(p), nil }

var _ io.Writer = NopWriter{}
