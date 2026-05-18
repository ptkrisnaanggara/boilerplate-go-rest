package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"boilerplate-go-rest/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestRequestIDMiddleware_GeneratesID(t *testing.T) {
	router := gin.New()
	router.Use(RequestIDMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	requestID := w.Header().Get("X-Request-Id")
	if requestID == "" {
		t.Error("X-Request-Id header should be set")
	}
	// Should be a valid UUID
	if _, err := uuid.Parse(requestID); err != nil {
		t.Errorf("X-Request-Id should be a valid UUID, got %s", requestID)
	}
}

func TestRequestIDMiddleware_PreservesExisting(t *testing.T) {
	router := gin.New()
	router.Use(RequestIDMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Request-Id", "my-custom-id")
	router.ServeHTTP(w, req)

	requestID := w.Header().Get("X-Request-Id")
	if requestID != "my-custom-id" {
		t.Errorf("got %s, want my-custom-id", requestID)
	}
}

func TestSecureHeadersMiddleware(t *testing.T) {
	router := gin.New()
	router.Use(SecureHeadersMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	headers := map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"X-XSS-Protection":          "1; mode=block",
		"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
		"Referrer-Policy":           "strict-origin-when-cross-origin",
		"Cache-Control":             "no-store, no-cache, must-revalidate",
		"Pragma":                    "no-cache",
	}

	for key, expected := range headers {
		got := w.Header().Get(key)
		if got != expected {
			t.Errorf("header %s: got %s, want %s", key, got, expected)
		}
	}
}

func TestApiKeyMiddleware_Valid(t *testing.T) {
	router := gin.New()
	router.Use(ApiKeyMiddleware("test-api-key"))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "test-api-key")
	router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("got status %d, want 200", w.Code)
	}
}

func TestApiKeyMiddleware_Missing(t *testing.T) {
	router := gin.New()
	router.Use(ApiKeyMiddleware("test-api-key"))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != 401 {
		t.Errorf("got status %d, want 401", w.Code)
	}
}

func TestApiKeyMiddleware_Invalid(t *testing.T) {
	router := gin.New()
	router.Use(ApiKeyMiddleware("test-api-key"))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "wrong-key")
	router.ServeHTTP(w, req)

	if w.Code != 401 {
		t.Errorf("got status %d, want 401", w.Code)
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	router := gin.New()
	router.Use(RecoveryMiddleware())
	router.GET("/panic", func(c *gin.Context) {
		panic("something went wrong")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/panic", nil)
	router.ServeHTTP(w, req)

	if w.Code != 500 {
		t.Errorf("got status %d, want 500", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "Internal server error") {
		t.Errorf("body should contain 'Internal server error', got %s", body)
	}
}

func TestRequiredHeadersMiddleware_Valid(t *testing.T) {
	router := gin.New()
	router.Use(RequiredHeadersMiddleware())
	router.GET("/test", func(c *gin.Context) {
		correlationID, _ := c.Get("correlation_id")
		c.String(200, correlationID.(string))
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Correlation-Id", "corr-123")
	req.Header.Set("X-Transmission-Date-Time", "2024-01-01T00:00:00Z")
	router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("got status %d, want 200", w.Code)
	}
	if w.Body.String() != "corr-123" {
		t.Errorf("got body %s, want corr-123", w.Body.String())
	}
}

func TestRequiredHeadersMiddleware_MissingCorrelation(t *testing.T) {
	router := gin.New()
	router.Use(RequiredHeadersMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Errorf("got status %d, want 400", w.Code)
	}
}

func TestRequiredHeadersMiddleware_MissingTransmission(t *testing.T) {
	router := gin.New()
	router.Use(RequiredHeadersMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Correlation-Id", "corr-123")
	router.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Errorf("got status %d, want 400", w.Code)
	}
}

func TestBodySizeLimitMiddleware_WithinLimit(t *testing.T) {
	router := gin.New()
	router.Use(BodySizeLimitMiddleware(1024))
	router.POST("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	body := strings.NewReader(`{"name":"test"}`)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/test", body)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("got status %d, want 200", w.Code)
	}
}

func TestBodySizeLimitMiddleware_ExceedsLimit(t *testing.T) {
	router := gin.New()
	router.Use(BodySizeLimitMiddleware(10)) // 10 bytes limit
	router.POST("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	body := strings.NewReader(`{"name":"this is a very long body that exceeds the limit"}`)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/test", body)
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = int64(body.Len())
	router.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Errorf("got status %d, want 400", w.Code)
	}
}

func TestAuthMiddleware_NoHeader(t *testing.T) {
	cfg := config.JWTConfig{
		Secret: "test-secret-32-chars-minimum-here",
		Issuer: "test",
	}

	router := gin.New()
	router.Use(AuthMiddleware(cfg))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != 401 {
		t.Errorf("got status %d, want 401", w.Code)
	}
}

func TestAuthMiddleware_InvalidFormat(t *testing.T) {
	cfg := config.JWTConfig{
		Secret: "test-secret-32-chars-minimum-here",
		Issuer: "test",
	}

	router := gin.New()
	router.Use(AuthMiddleware(cfg))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Basic abc123")
	router.ServeHTTP(w, req)

	if w.Code != 401 {
		t.Errorf("got status %d, want 401", w.Code)
	}
}

func TestAuthMiddleware_ValidToken(t *testing.T) {
	secret := "test-secret-32-chars-minimum-here"
	cfg := config.JWTConfig{
		Secret:            secret,
		Issuer:            "test",
		AccessTokenExpiry: 15 * time.Minute,
	}

	// Generate a valid token
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id":  float64(42),
		"user_uid": "uid-abc",
		"role":     "admin",
		"type":     "access",
		"iss":      "test",
		"iat":      now.Unix(),
		"exp":      now.Add(15 * time.Minute).Unix(),
		"jti":      uuid.New().String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	var capturedUserID uint
	var capturedRole string

	router := gin.New()
	router.Use(AuthMiddleware(cfg))
	router.GET("/test", func(c *gin.Context) {
		capturedUserID = GetUserID(c)
		capturedRole = GetUserRole(c)
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("got status %d, want 200", w.Code)
	}
	if capturedUserID != 42 {
		t.Errorf("got user_id %d, want 42", capturedUserID)
	}
	if capturedRole != "admin" {
		t.Errorf("got role %s, want admin", capturedRole)
	}
}

func TestAuthMiddleware_ExpiredToken(t *testing.T) {
	secret := "test-secret-32-chars-minimum-here"
	cfg := config.JWTConfig{
		Secret: secret,
		Issuer: "test",
	}

	// Generate an expired token
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id":  float64(1),
		"user_uid": "uid",
		"role":     "user",
		"type":     "access",
		"iss":      "test",
		"iat":      now.Add(-2 * time.Hour).Unix(),
		"exp":      now.Add(-1 * time.Hour).Unix(), // expired 1 hour ago
		"jti":      uuid.New().String(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	router := gin.New()
	router.Use(AuthMiddleware(cfg))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	router.ServeHTTP(w, req)

	if w.Code != 401 {
		t.Errorf("got status %d, want 401", w.Code)
	}
}

func TestRequireRole_Allowed(t *testing.T) {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_role", "admin")
		c.Next()
	})
	router.Use(RequireRole("admin", "superadmin"))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("got status %d, want 200", w.Code)
	}
}

func TestRequireRole_Denied(t *testing.T) {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_role", "user")
		c.Next()
	})
	router.Use(RequireRole("admin", "superadmin"))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != 403 {
		t.Errorf("got status %d, want 403", w.Code)
	}
}

func TestRequireRole_NoRole(t *testing.T) {
	router := gin.New()
	router.Use(RequireRole("admin"))
	router.GET("/test", func(c *gin.Context) {
		c.String(200, "ok")
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test", nil)
	router.ServeHTTP(w, req)

	if w.Code != 403 {
		t.Errorf("got status %d, want 403", w.Code)
	}
}
