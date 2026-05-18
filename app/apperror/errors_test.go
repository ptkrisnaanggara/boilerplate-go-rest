package apperror

import (
	"errors"
	"net/http"
	"testing"
)

func TestErrorConstructors(t *testing.T) {
	tests := []struct {
		name       string
		err        *AppError
		wantCode   Code
		wantStatus int
	}{
		{"Internal", Internal("something broke"), CodeInternal, http.StatusInternalServerError},
		{"NotFound", NotFound("user"), CodeNotFound, http.StatusNotFound},
		{"BadRequest", BadRequest("invalid input"), CodeBadRequest, http.StatusBadRequest},
		{"Unauthorized", Unauthorized("no token"), CodeUnauthorized, http.StatusUnauthorized},
		{"Forbidden", Forbidden("no access"), CodeForbidden, http.StatusForbidden},
		{"Conflict", Conflict("already exists"), CodeConflict, http.StatusConflict},
		{"TooManyRequests", TooManyRequests("slow down"), CodeTooManyReqs, http.StatusTooManyRequests},
		{"Timeout", Timeout("took too long"), CodeTimeout, http.StatusGatewayTimeout},
		{"ServiceUnavailable", ServiceUnavailable("down"), CodeServiceUnavail, http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Code != tt.wantCode {
				t.Errorf("got code %s, want %s", tt.err.Code, tt.wantCode)
			}
			if tt.err.HTTPStatus != tt.wantStatus {
				t.Errorf("got status %d, want %d", tt.err.HTTPStatus, tt.wantStatus)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	fields := map[string]string{
		"email":    "email is required",
		"password": "password must be at least 6 characters",
	}
	err := Validation("validation failed", fields)

	if err.Code != CodeValidation {
		t.Errorf("got code %s, want %s", err.Code, CodeValidation)
	}
	if err.HTTPStatus != http.StatusUnprocessableEntity {
		t.Errorf("got status %d, want %d", err.HTTPStatus, http.StatusUnprocessableEntity)
	}
	if len(err.Fields) != 2 {
		t.Errorf("got %d fields, want 2", len(err.Fields))
	}
	if err.Fields["email"] != "email is required" {
		t.Errorf("got field email=%s, want 'email is required'", err.Fields["email"])
	}
}

func TestErrorWrapping(t *testing.T) {
	originalErr := errors.New("connection refused")
	appErr := Internal("database error").Wrap(originalErr)

	// Test Error() includes wrapped error
	errMsg := appErr.Error()
	if errMsg == "" {
		t.Error("Error() returned empty string")
	}

	// Test Unwrap
	unwrapped := appErr.Unwrap()
	if unwrapped != originalErr {
		t.Error("Unwrap() did not return original error")
	}

	// Test errors.Is with unwrapped error
	if !errors.Is(appErr, originalErr) {
		t.Error("errors.Is should find the wrapped error")
	}
}

func TestErrorsAs(t *testing.T) {
	appErr := NotFound("user").WithDetail("user with id 123 not found")

	var target *AppError
	if !errors.As(appErr, &target) {
		t.Error("errors.As should work with AppError")
	}
	if target.Code != CodeNotFound {
		t.Errorf("got code %s, want %s", target.Code, CodeNotFound)
	}
	if target.Detail != "user with id 123 not found" {
		t.Errorf("got detail %s, want 'user with id 123 not found'", target.Detail)
	}
}

func TestErrorIs(t *testing.T) {
	err1 := NotFound("user")
	err2 := NotFound("post")

	// Same code should match
	if !err1.Is(err2) {
		t.Error("errors with same code should match via Is()")
	}

	// Different code should not match
	err3 := BadRequest("invalid")
	if err1.Is(err3) {
		t.Error("errors with different codes should not match via Is()")
	}
}

func TestWithDetail(t *testing.T) {
	err := Internal("error").WithDetail("extra info")
	if err.Detail != "extra info" {
		t.Errorf("got detail %s, want 'extra info'", err.Detail)
	}
}

func TestWithFields(t *testing.T) {
	fields := map[string]string{"name": "required"}
	err := BadRequest("bad").WithFields(fields)
	if err.Fields["name"] != "required" {
		t.Errorf("got field name=%s, want 'required'", err.Fields["name"])
	}
}

func TestFromError(t *testing.T) {
	// nil error
	if FromError(nil) != nil {
		t.Error("FromError(nil) should return nil")
	}

	// AppError passthrough
	appErr := NotFound("user")
	result := FromError(appErr)
	if result.Code != CodeNotFound {
		t.Errorf("got code %s, want %s", result.Code, CodeNotFound)
	}

	// Generic error wraps as Internal
	genericErr := errors.New("something went wrong")
	result = FromError(genericErr)
	if result.Code != CodeInternal {
		t.Errorf("got code %s, want %s", result.Code, CodeInternal)
	}
	if result.Err != genericErr {
		t.Error("wrapped error should be the original")
	}
}

func TestHTTPStatusFromError(t *testing.T) {
	appErr := Forbidden("no access")
	status := HTTPStatusFromError(appErr)
	if status != http.StatusForbidden {
		t.Errorf("got status %d, want %d", status, http.StatusForbidden)
	}

	// Generic error should return 500
	genericErr := errors.New("oops")
	status = HTTPStatusFromError(genericErr)
	if status != http.StatusInternalServerError {
		t.Errorf("got status %d, want %d", status, http.StatusInternalServerError)
	}
}
