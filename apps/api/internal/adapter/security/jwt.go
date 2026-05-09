package security

import (
	"fmt"
	"time"

	"aura.local/aura/apps/api/internal/core/identity"

	"github.com/golang-jwt/jwt/v5"
)

// TokenIssuer issues and validates Aura access tokens.
type TokenIssuer struct {
	issuer string
	secret []byte
}

// NewTokenIssuer creates an HS256 token issuer.
func NewTokenIssuer(issuer, secret string) TokenIssuer {
	return TokenIssuer{issuer: issuer, secret: []byte(secret)}
}

type accessClaims struct {
	SessionID string `json:"sid"`
	UserID    string `json:"uid"`
	TenantID  string `json:"tid"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	jwt.RegisteredClaims
}

// Issue creates a signed access token.
func (i TokenIssuer) Issue(subject identity.AuthSubject, sessionID string, ttl time.Duration, now time.Time) (string, time.Time, error) {
	expiresAt := now.Add(ttl)
	claims := accessClaims{
		SessionID: sessionID,
		UserID:    subject.UserID,
		TenantID:  subject.TenantID,
		Email:     subject.Email,
		Role:      subject.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    i.issuer,
			Subject:   subject.UserID,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(i.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

// Validate verifies and extracts access claims.
func (i TokenIssuer) Validate(raw string) (identity.AccessClaims, error) {
	claims := &accessClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return i.secret, nil
	}, jwt.WithIssuer(i.issuer))
	if err != nil || !token.Valid {
		return identity.AccessClaims{}, identity.ErrSessionUnavailable
	}
	return identity.AccessClaims{
		SessionID: claims.SessionID,
		UserID:    claims.UserID,
		TenantID:  claims.TenantID,
		Email:     claims.Email,
		Role:      claims.Role,
		ExpiresAt: claims.ExpiresAt.Time,
	}, nil
}
