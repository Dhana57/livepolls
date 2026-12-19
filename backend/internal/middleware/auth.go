package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(secret, userID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func parse(c *gin.Context, secret string) (string, error) {
	h := c.GetHeader("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return "", errors.New("missing bearer token")
	}
	claims := &jwt.RegisteredClaims{}
	tok, err := jwt.ParseWithClaims(strings.TrimPrefix(h, "Bearer "), claims,
		func(t *jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !tok.Valid || claims.Subject == "" {
		return "", errors.New("invalid token")
	}
	return claims.Subject, nil
}

// Auth rejects requests without a valid JWT.
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, err := parse(c, secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "please log in to continue"})
			return
		}
		c.Set("userID", uid)
		c.Next()
	}
}

// OptionalAuth sets userID when a valid token is present but never blocks.
func OptionalAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if uid, err := parse(c, secret); err == nil {
			c.Set("userID", uid)
		}
		c.Next()
	}
}
