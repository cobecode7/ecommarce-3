package utils

import (
	"time"

	"github.com/ecommerce/backend/internal/middleware"
	"github.com/golang-jwt/jwt/v5"
)

// GenerateJWT generates a JWT token for a user
func GenerateJWT(userID uint, email, role, secret string, expiry time.Duration) (string, error) {
	claims := &middleware.Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ParseDuration parses duration string (e.g., "24h", "30m")
func ParseDuration(duration string) time.Duration {
	d, err := time.ParseDuration(duration)
	if err != nil {
		return 24 * time.Hour // Default to 24 hours
	}
	return d
}
