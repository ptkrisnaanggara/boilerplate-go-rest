package logger

import (
	"context"
	"testing"
)

func TestInit(t *testing.T) {
	// Should not panic
	Init("development", "test-app")
	Init("production", "test-app")
}

func TestGet(t *testing.T) {
	Init("development", "test-app")
	l := Get()
	if l == nil {
		t.Error("Get() returned nil")
	}
}

func TestWithContext(t *testing.T) {
	Init("development", "test-app")

	ctx := context.Background()
	ctx = context.WithValue(ctx, RequestIDKey, "req-123")
	ctx = context.WithValue(ctx, UserIDKey, uint(42))

	l := WithContext(ctx)
	if l == nil {
		t.Error("WithContext() returned nil")
	}
}

func TestWithContextEmpty(t *testing.T) {
	Init("development", "test-app")

	ctx := context.Background()
	l := WithContext(ctx)
	if l == nil {
		t.Error("WithContext() with empty context returned nil")
	}
}

func TestLogFunctions(t *testing.T) {
	Init("development", "test-app")
	ctx := context.Background()

	// These should not panic
	Info(ctx, "test info message")
	Debug(ctx, "test debug message")
	Warn(ctx, "test warn message")
	Error(ctx, "test error message", nil)
	Error(ctx, "test error with err", context.DeadlineExceeded)
}

func TestLogHTTPRequest(t *testing.T) {
	Init("development", "test-app")
	ctx := context.Background()

	// Should not panic for various status codes
	LogHTTPRequest(ctx, HTTPRequestLog{
		Method:     "GET",
		Path:       "/test",
		StatusCode: 200,
		ClientIP:   "127.0.0.1",
	})

	LogHTTPRequest(ctx, HTTPRequestLog{
		Method:     "POST",
		Path:       "/error",
		StatusCode: 500,
		Error:      "something failed",
	})

	LogHTTPRequest(ctx, HTTPRequestLog{
		Method:     "GET",
		Path:       "/notfound",
		StatusCode: 404,
	})
}
