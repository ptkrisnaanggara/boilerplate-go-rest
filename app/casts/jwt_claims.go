package casts

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JwtClaims represents JWT token claims
type JwtClaims struct {
	UserID    uint   `json:"user_id"`
	UserUid   string `json:"user_uid"`
	ExpiredAt int64  `json:"expired_at"`
}

// Token represents the token response structure
type Token struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

// NewJwtClaims creates a new JWT claims map
func NewJwtClaims(userID uint, expiredAt int64, userUid string) jwt.MapClaims {
	return jwt.MapClaims{
		"user_id":    userID,
		"user_uid":   userUid,
		"expired_at": expiredAt,
	}
}

// ParseJwtClaims parses JWT claims from the token
func ParseJwtClaims(claims jwt.Claims) JwtClaims {
	mapClaims := claims.(jwt.MapClaims)
	userID := uint(mapClaims["user_id"].(float64))
	userUid := mapClaims["user_uid"].(string)
	expiredAt := int64(mapClaims["expired_at"].(float64))
	return JwtClaims{
		UserID:    userID,
		ExpiredAt: expiredAt,
		UserUid:   userUid,
	}
}

// GenerateTokenResponse creates a token response structure
func GenerateTokenResponse(token string, expiresIn int) *Token {
	return &Token{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(expiresIn),
	}
}

// GetExpirationTime returns the expiration timestamp based on minutes from now
func GetExpirationTime(minutes int) int64 {
	return time.Now().Add(time.Duration(minutes) * time.Minute).Unix()
}
