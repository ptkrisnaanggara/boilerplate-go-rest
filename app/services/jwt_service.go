package services

import (
	"context"
	"errors"
	"time"

	"boilerplate-go-rest/app/apperror"
	"boilerplate-go-rest/config"
	"boilerplate-go-rest/facades"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// TokenPair represents access + refresh token pair
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

// JWTService handles JWT token operations
type JWTService struct {
	cfg config.JWTConfig
}

// NewJWTService creates a new JWT service
func NewJWTService(cfg config.JWTConfig) *JWTService {
	return &JWTService{cfg: cfg}
}

// GenerateTokenPair creates both access and refresh tokens
func (s *JWTService) GenerateTokenPair(userID uint, userUID string, role string) (*TokenPair, error) {
	accessToken, err := s.generateAccessToken(userID, userUID, role)
	if err != nil {
		return nil, apperror.Internal("Failed to generate access token").Wrap(err)
	}

	refreshToken, err := s.generateRefreshToken(userID, userUID)
	if err != nil {
		return nil, apperror.Internal("Failed to generate refresh token").Wrap(err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(s.cfg.AccessTokenExpiry.Seconds()),
	}, nil
}

// generateAccessToken creates a short-lived access token
func (s *JWTService) generateAccessToken(userID uint, userUID string, role string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id":  userID,
		"user_uid": userUID,
		"role":     role,
		"type":     "access",
		"iss":      s.cfg.Issuer,
		"iat":      now.Unix(),
		"exp":      now.Add(s.cfg.AccessTokenExpiry).Unix(),
		"jti":      uuid.New().String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.Secret))
}

// generateRefreshToken creates a long-lived refresh token
func (s *JWTService) generateRefreshToken(userID uint, userUID string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id":  userID,
		"user_uid": userUID,
		"type":     "refresh",
		"iss":      s.cfg.Issuer,
		"iat":      now.Unix(),
		"exp":      now.Add(s.cfg.RefreshTokenExpiry).Unix(),
		"jti":      uuid.New().String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.Secret))
}

// ValidateToken validates a JWT token and returns claims
func (s *JWTService) ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(s.cfg.Secret), nil
	})

	if err != nil {
		return nil, apperror.Unauthorized("Invalid token").Wrap(err)
	}

	if !token.Valid {
		return nil, apperror.Unauthorized("Token is not valid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, apperror.Unauthorized("Invalid token claims")
	}

	return claims, nil
}

// RefreshAccessToken validates a refresh token and issues a new token pair
func (s *JWTService) RefreshAccessToken(ctx context.Context, refreshTokenString string) (*TokenPair, error) {
	claims, err := s.ValidateToken(refreshTokenString)
	if err != nil {
		return nil, err
	}

	// Ensure it's a refresh token
	tokenType, _ := claims["type"].(string)
	if tokenType != "refresh" {
		return nil, apperror.Unauthorized("Invalid token type for refresh")
	}

	// Check if refresh token is blacklisted
	if facades.RedisClient != nil {
		exists, _ := facades.RedisClient.Exists(ctx, "blacklist:"+refreshTokenString).Result()
		if exists > 0 {
			return nil, apperror.Unauthorized("Refresh token has been revoked")
		}
	}

	// Extract user info
	userID := uint(claims["user_id"].(float64))
	userUID, _ := claims["user_uid"].(string)

	// Blacklist the old refresh token (rotation)
	if facades.RedisClient != nil {
		facades.RedisClient.SetEx(ctx, "blacklist:"+refreshTokenString, "1", s.cfg.RefreshTokenExpiry)
	}

	// Generate new token pair
	return s.GenerateTokenPair(userID, userUID, "user")
}

// RevokeToken blacklists a token
func (s *JWTService) RevokeToken(ctx context.Context, tokenString string) error {
	if facades.RedisClient == nil {
		return nil
	}
	return facades.RedisClient.SetEx(ctx, "blacklist:"+tokenString, "1", s.cfg.AccessTokenExpiry).Err()
}

// ValidateTokenStatic validates a JWT token (package-level function for middleware use)
func ValidateToken(tokenString string, secret string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(secret), nil
	})
	return token, err
}

// GenerateUID creates a unique identifier
func GenerateUID() string {
	return uuid.New().String()
}
