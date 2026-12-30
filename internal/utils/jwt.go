package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	PurposeSession = "session"
	PurposeMFA     = "mfa"

	SessionTTL = 30 * 24 * time.Hour
	MFATTL     = 5 * time.Minute
)

type Claims struct {
	Purpose string `json:"purpose"`
	Version int    `json:"ver"`
	jwt.RegisteredClaims
}

// jwtSecret is read on each use because .env is loaded after package initialisation.
func jwtSecret() ([]byte, error) {
	s := os.Getenv("JWT_SECRET")
	if len(s) < 32 {
		return nil, errors.New("JWT_SECRET must be set to at least 32 characters")
	}
	return []byte(s), nil
}

func CheckJWTSecret() error { _, err := jwtSecret(); return err }

func GenerateToken(userID, purpose string, version int, ttl time.Duration) (string, error) {
	secret, err := jwtSecret()
	if err != nil {
		return "", err
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Purpose: purpose,
		Version: version,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
		},
	}).SignedString(secret)
}

func ParseToken(token, purpose string) (*Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return jwtSecret() },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	if claims.Purpose != purpose || claims.Subject == "" {
		return nil, errors.New("wrong token type")
	}
	return &claims, nil
}
