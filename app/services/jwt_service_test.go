package services

import (
	"os"
	"testing"
	"time"

	"boilerplate-go-rest/config"
)

func getTestJWTConfig() config.JWTConfig {
	return config.JWTConfig{
		Secret:             "test-secret-key-at-least-32-characters-long",
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		Issuer:             "test-issuer",
	}
}

func TestGenerateTokenPair(t *testing.T) {
	svc := NewJWTService(getTestJWTConfig())

	pair, err := svc.GenerateTokenPair(1, "user-uid-123", "admin")
	if err != nil {
		t.Fatalf("GenerateTokenPair() error: %v", err)
	}

	if pair.AccessToken == "" {
		t.Error("AccessToken is empty")
	}
	if pair.RefreshToken == "" {
		t.Error("RefreshToken is empty")
	}
	if pair.TokenType != "Bearer" {
		t.Errorf("got token type %s, want Bearer", pair.TokenType)
	}
	if pair.ExpiresIn != 900 { // 15 minutes in seconds
		t.Errorf("got expires_in %d, want 900", pair.ExpiresIn)
	}

	// Access and refresh tokens should be different
	if pair.AccessToken == pair.RefreshToken {
		t.Error("Access and refresh tokens should be different")
	}
}

func TestValidateToken(t *testing.T) {
	svc := NewJWTService(getTestJWTConfig())

	pair, _ := svc.GenerateTokenPair(42, "uid-abc", "user")

	// Validate access token
	claims, err := svc.ValidateToken(pair.AccessToken)
	if err != nil {
		t.Fatalf("ValidateToken() error: %v", err)
	}

	if uint(claims["user_id"].(float64)) != 42 {
		t.Errorf("got user_id %v, want 42", claims["user_id"])
	}
	if claims["user_uid"] != "uid-abc" {
		t.Errorf("got user_uid %v, want uid-abc", claims["user_uid"])
	}
	if claims["role"] != "user" {
		t.Errorf("got role %v, want user", claims["role"])
	}
	if claims["type"] != "access" {
		t.Errorf("got type %v, want access", claims["type"])
	}
	if claims["iss"] != "test-issuer" {
		t.Errorf("got issuer %v, want test-issuer", claims["iss"])
	}
}

func TestValidateTokenInvalid(t *testing.T) {
	svc := NewJWTService(getTestJWTConfig())

	// Invalid token
	_, err := svc.ValidateToken("invalid.token.string")
	if err == nil {
		t.Error("ValidateToken() should fail for invalid token")
	}

	// Empty token
	_, err = svc.ValidateToken("")
	if err == nil {
		t.Error("ValidateToken() should fail for empty token")
	}
}

func TestValidateTokenWrongSecret(t *testing.T) {
	svc := NewJWTService(getTestJWTConfig())
	pair, _ := svc.GenerateTokenPair(1, "uid", "user")

	// Validate with different secret
	wrongSvc := NewJWTService(config.JWTConfig{
		Secret:             "different-secret-key-at-least-32-chars",
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		Issuer:             "test-issuer",
	})

	_, err := wrongSvc.ValidateToken(pair.AccessToken)
	if err == nil {
		t.Error("ValidateToken() should fail with wrong secret")
	}
}

func TestValidateRefreshToken(t *testing.T) {
	svc := NewJWTService(getTestJWTConfig())

	pair, _ := svc.GenerateTokenPair(10, "uid-xyz", "admin")

	claims, err := svc.ValidateToken(pair.RefreshToken)
	if err != nil {
		t.Fatalf("ValidateToken(refresh) error: %v", err)
	}

	if claims["type"] != "refresh" {
		t.Errorf("got type %v, want refresh", claims["type"])
	}
	if uint(claims["user_id"].(float64)) != 10 {
		t.Errorf("got user_id %v, want 10", claims["user_id"])
	}
}

func TestValidateTokenStatic(t *testing.T) {
	svc := NewJWTService(getTestJWTConfig())
	pair, _ := svc.GenerateTokenPair(1, "uid", "user")

	token, err := ValidateToken(pair.AccessToken, getTestJWTConfig().Secret)
	if err != nil {
		t.Fatalf("ValidateToken() error: %v", err)
	}
	if !token.Valid {
		t.Error("token should be valid")
	}
}

func TestGenerateUID(t *testing.T) {
	uid1 := GenerateUID()
	uid2 := GenerateUID()

	if uid1 == "" {
		t.Error("GenerateUID() returned empty string")
	}
	if uid1 == uid2 {
		t.Error("GenerateUID() should produce unique values")
	}
	if len(uid1) != 36 {
		t.Errorf("got length %d, want 36", len(uid1))
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
