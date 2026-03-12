package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AdminClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func IssueAdminToken(secret string, issuer string, username string, ttl time.Duration) (string, time.Time, error) {
	if secret == "" {
		return "", time.Time{}, fmt.Errorf("jwt secret is required")
	}

	now := time.Now().UTC()
	expiresAt := now.Add(ttl)

	claims := AdminClaims{
		Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   username,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign admin token: %w", err)
	}

	return signed, expiresAt, nil
}

func ParseAdminToken(secret string, tokenText string) (AdminClaims, error) {
	claims := AdminClaims{}

	if secret == "" {
		return claims, fmt.Errorf("jwt secret is required")
	}

	token, err := jwt.ParseWithClaims(tokenText, &claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return AdminClaims{}, fmt.Errorf("parse admin token: %w", err)
	}
	if !token.Valid {
		return AdminClaims{}, fmt.Errorf("invalid admin token")
	}
	if claims.Role != "admin" {
		return AdminClaims{}, fmt.Errorf("invalid role claim")
	}

	return claims, nil
}
