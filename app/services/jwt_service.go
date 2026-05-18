package services

import (
	"errors"
	"os"

	"boilerplate-go-rest/app/casts"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JwtService handles JWT token operations
type JwtService struct{}

// GenerateToken creates a new JWT token for a user
func (s *JwtService) GenerateToken(userID uint, userUid string) (string, int64, error) {
	expirationTime := casts.GetExpirationTime(60) // 60 minutes default

	claims := casts.NewJwtClaims(userID, expirationTime, userUid)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your_default_secret_key"
	}

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", 0, err
	}

	return tokenString, expirationTime, nil
}

// ValidateToken validates a JWT token and returns the token object
func ValidateToken(tokenString string) (*jwt.Token, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your_default_secret_key"
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(secret), nil
	})

	return token, err
}

// ExtractClaims extracts claims from a validated token
func (s *JwtService) ExtractClaims(token *jwt.Token) jwt.Claims {
	return token.Claims
}

// GenerateUID creates a unique identifier using UUID
func GenerateUID() string {
	return uuid.New().String()
}
