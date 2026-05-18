package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHelloWorld(t *testing.T) {
	router := gin.New()
	ctrl := &Controller{}
	router.GET("/", ctrl.HelloWorld)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("got status %d, want 200", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp["message"] != "Welcome to Go API Boilerplate!" {
		t.Errorf("got message %v, want 'Welcome to Go API Boilerplate!'", resp["message"])
	}

	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatal("data field missing or wrong type")
	}
	if data["greeting"] != "Hello World!" {
		t.Errorf("got greeting %v, want 'Hello World!'", data["greeting"])
	}
}

func TestHealthCheck(t *testing.T) {
	router := gin.New()
	ctrl := &Controller{}
	router.GET("/health", ctrl.HealthCheck)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	// Without DB/Redis connections, health check should return 503
	// because facades.SqlDB and facades.RedisClient are nil
	if w.Code != 503 {
		t.Errorf("got status %d, want 503 (no DB/Redis)", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatal("data field missing or wrong type")
	}

	if data["status"] != "unhealthy" {
		t.Errorf("got status %v, want 'unhealthy'", data["status"])
	}

	checks, ok := data["checks"].(map[string]interface{})
	if !ok {
		t.Fatal("checks field missing")
	}

	dbCheck, ok := checks["database"].(map[string]interface{})
	if !ok {
		t.Fatal("database check missing")
	}
	if dbCheck["status"] != "down" {
		t.Errorf("got db status %v, want 'down'", dbCheck["status"])
	}
}

func TestProfile(t *testing.T) {
	router := gin.New()
	ctrl := &Controller{}

	// Simulate auth middleware setting user context
	router.Use(func(c *gin.Context) {
		c.Set("user_id", uint(42))
		c.Set("user_uid", "uid-abc-123")
		c.Set("user_role", "admin")
		c.Next()
	})
	router.GET("/profile", ctrl.Profile)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/profile", nil)
	router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("got status %d, want 200", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatal("data field missing")
	}

	if uint(data["user_id"].(float64)) != 42 {
		t.Errorf("got user_id %v, want 42", data["user_id"])
	}
	if data["user_uid"] != "uid-abc-123" {
		t.Errorf("got user_uid %v, want uid-abc-123", data["user_uid"])
	}
	if data["role"] != "admin" {
		t.Errorf("got role %v, want admin", data["role"])
	}
}
