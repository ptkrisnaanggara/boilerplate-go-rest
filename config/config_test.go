package config

import (
	"os"
	"testing"
	"time"
)

func setEnvVars(t *testing.T, vars map[string]string) {
	t.Helper()
	for k, v := range vars {
		os.Setenv(k, v)
	}
	t.Cleanup(func() {
		for k := range vars {
			os.Unsetenv(k)
		}
	})
}

func TestLoadWithMinimalConfig(t *testing.T) {
	setEnvVars(t, map[string]string{
		"PG_DB":   "testdb",
		"PG_USER": "testuser",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Database.Name != "testdb" {
		t.Errorf("got DB name %s, want testdb", cfg.Database.Name)
	}
	if cfg.Database.User != "testuser" {
		t.Errorf("got DB user %s, want testuser", cfg.Database.User)
	}
}

func TestLoadValidationFailsMissingDB(t *testing.T) {
	// Clear all PG vars
	os.Unsetenv("PG_DB")
	os.Unsetenv("PG_USER")

	_, err := Load()
	if err == nil {
		t.Error("Load() should fail when PG_DB and PG_USER are missing")
	}
}

func TestLoadValidationFailsJWTInProduction(t *testing.T) {
	setEnvVars(t, map[string]string{
		"PG_DB":      "testdb",
		"PG_USER":    "testuser",
		"APP_ENV":    "production",
		"JWT_SECRET": "",
	})

	_, err := Load()
	if err == nil {
		t.Error("Load() should fail when JWT_SECRET is empty in production")
	}
}

func TestLoadDefaults(t *testing.T) {
	setEnvVars(t, map[string]string{
		"PG_DB":   "testdb",
		"PG_USER": "testuser",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Check defaults
	if cfg.App.Env != "development" {
		t.Errorf("got env %s, want development", cfg.App.Env)
	}
	if cfg.Server.Port != "8080" {
		t.Errorf("got port %s, want 8080", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 15*time.Second {
		t.Errorf("got read timeout %v, want 15s", cfg.Server.ReadTimeout)
	}
	if cfg.Database.MaxOpenConns != 100 {
		t.Errorf("got max open conns %d, want 100", cfg.Database.MaxOpenConns)
	}
	if cfg.RateLimit.Requests != 100 {
		t.Errorf("got rate limit %d, want 100", cfg.RateLimit.Requests)
	}
	if cfg.Redis.PoolSize != 20 {
		t.Errorf("got pool size %d, want 20", cfg.Redis.PoolSize)
	}
}

func TestLoadCustomValues(t *testing.T) {
	setEnvVars(t, map[string]string{
		"PG_DB":                "mydb",
		"PG_USER":             "myuser",
		"PG_PASSWORD":         "secret",
		"PG_HOST":             "db.example.com",
		"PG_PORT":             "5433",
		"APP_ENV":             "production",
		"APP_PORT":            "9090",
		"JWT_SECRET":          "super-secret-key-at-least-32-chars",
		"JWT_ACCESS_EXPIRY":   "30m",
		"JWT_REFRESH_EXPIRY":  "72h",
		"RATE_LIMIT_REQUESTS": "50",
		"RATE_LIMIT_WINDOW":   "2m",
		"CORS_ALLOWED_ORIGINS": "https://example.com,https://app.example.com",
		"REDIS_POOL_SIZE":     "50",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Database.Host != "db.example.com" {
		t.Errorf("got host %s, want db.example.com", cfg.Database.Host)
	}
	if cfg.Database.Port != "5433" {
		t.Errorf("got port %s, want 5433", cfg.Database.Port)
	}
	if cfg.Server.Port != "9090" {
		t.Errorf("got port %s, want 9090", cfg.Server.Port)
	}
	if cfg.JWT.AccessTokenExpiry != 30*time.Minute {
		t.Errorf("got access expiry %v, want 30m", cfg.JWT.AccessTokenExpiry)
	}
	if cfg.JWT.RefreshTokenExpiry != 72*time.Hour {
		t.Errorf("got refresh expiry %v, want 72h", cfg.JWT.RefreshTokenExpiry)
	}
	if cfg.RateLimit.Requests != 50 {
		t.Errorf("got rate limit %d, want 50", cfg.RateLimit.Requests)
	}
	if cfg.RateLimit.Window != 2*time.Minute {
		t.Errorf("got window %v, want 2m", cfg.RateLimit.Window)
	}
	if len(cfg.CORS.AllowedOrigins) != 2 {
		t.Errorf("got %d origins, want 2", len(cfg.CORS.AllowedOrigins))
	}
	if cfg.Redis.PoolSize != 50 {
		t.Errorf("got pool size %d, want 50", cfg.Redis.PoolSize)
	}
}

func TestIsDevelopment(t *testing.T) {
	setEnvVars(t, map[string]string{
		"PG_DB":   "testdb",
		"PG_USER": "testuser",
		"APP_ENV": "development",
	})

	cfg, _ := Load()
	if !cfg.IsDevelopment() {
		t.Error("IsDevelopment() should return true")
	}
	if cfg.IsProduction() {
		t.Error("IsProduction() should return false")
	}
}

func TestIsProduction(t *testing.T) {
	setEnvVars(t, map[string]string{
		"PG_DB":      "testdb",
		"PG_USER":    "testuser",
		"APP_ENV":    "production",
		"JWT_SECRET": "production-secret-key-at-least-32-chars",
	})

	cfg, _ := Load()
	if !cfg.IsProduction() {
		t.Error("IsProduction() should return true")
	}
	if cfg.IsDevelopment() {
		t.Error("IsDevelopment() should return false")
	}
}

func TestDatabaseDSN(t *testing.T) {
	dbCfg := DatabaseConfig{
		Host:    "localhost",
		Port:    "5432",
		User:    "admin",
		Name:    "mydb",
		SSLMode: "disable",
	}

	dsn := dbCfg.DSN()
	expected := "host=localhost port=5432 user=admin dbname=mydb sslmode=disable TimeZone=UTC"
	if dsn != expected {
		t.Errorf("got DSN %s, want %s", dsn, expected)
	}

	// With password
	dbCfg.Password = "secret"
	dsn = dbCfg.DSN()
	if dsn != expected+" password=secret" {
		t.Errorf("got DSN %s, want %s", dsn, expected+" password=secret")
	}
}

func TestRedisAddr(t *testing.T) {
	redisCfg := RedisConfig{Host: "redis.local", Port: "6380"}
	if redisCfg.Addr() != "redis.local:6380" {
		t.Errorf("got addr %s, want redis.local:6380", redisCfg.Addr())
	}
}

func TestServerListenAddr(t *testing.T) {
	serverCfg := ServerConfig{Port: "3000"}
	if serverCfg.ListenAddr() != ":3000" {
		t.Errorf("got addr %s, want :3000", serverCfg.ListenAddr())
	}
}
