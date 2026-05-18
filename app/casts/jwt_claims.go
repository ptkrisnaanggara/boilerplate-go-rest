package casts

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JwtClaims represents parsed JWT token claims
type JwtClaims struct {
	UserID    uint   `json:"user_id"`
	UserUid   string `json:"user_uid"`
	Role      string `json:"role"`
	ExpiredAt int64  `json:"expired_at"`
	TokenType string `json:"type"`
}

// Token represents the token response structure
type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

// ParseJwtClaims parses JWT MapClaims into a typed struct
func ParseJwtClaims(claims jwt.MapClaims) JwtClaims {
	result := JwtClaims{}

	if userID, ok := claims["user_id"].(float64); ok {
		result.UserID = uint(userID)
	}
	if userUid, ok := claims["user_uid"].(string); ok {
		result.UserUid = userUid
	}
	if role, ok := claims["role"].(string); ok {
		result.Role = role
	}
	if exp, ok := claims["exp"].(float64); ok {
		result.ExpiredAt = int64(exp)
	}
	if tokenType, ok := claims["type"].(string); ok {
		result.TokenType = tokenType
	}

	return result
}

// GetExpirationTime returns the expiration timestamp based on duration from now
func GetExpirationTime(d time.Duration) int64 {
	return time.Now().Add(d).Unix()
}
