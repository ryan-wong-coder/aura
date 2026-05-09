package identity

import (
	"context"
	"time"
)

// RegisterTenantOwnerParams contains data needed to create the first tenant owner.
type RegisterTenantOwnerParams struct {
	Email        string
	DisplayName  string
	TenantName   string
	PasswordHash string
	Now          time.Time
}

// OAuthUserParams contains normalized OAuth profile data.
type OAuthUserParams struct {
	Provider    string
	Subject     string
	Email       string
	DisplayName string
	Now         time.Time
}

// Repository persists durable identity state.
type Repository interface {
	CreateTenantOwner(ctx context.Context, params RegisterTenantOwnerParams) (AuthSubject, error)
	FindSubjectByEmail(ctx context.Context, email string) (AuthSubject, string, bool, error)
	FindOrCreateOAuthSubject(ctx context.Context, params OAuthUserParams) (AuthSubject, error)
	RecordEmailChallenge(ctx context.Context, email, purpose, codeHash string, expiresAt, now time.Time) error
	CreateSession(ctx context.Context, session AuthSession) error
	GetSessionByRefreshHash(ctx context.Context, refreshHash string) (AuthSession, AuthSubject, error)
	GetSession(ctx context.Context, sessionID string) (AuthSession, AuthSubject, error)
	RotateSessionRefresh(ctx context.Context, sessionID, refreshHash string, expiresAt, now time.Time) error
	RevokeSession(ctx context.Context, sessionID string, now time.Time) error
}

// HotStore stores distributed, expiring authentication state.
type HotStore interface {
	AllowEmailCode(ctx context.Context, email, purpose string, limit int, window time.Duration) (bool, error)
	StoreEmailCode(ctx context.Context, email, purpose, codeHash string, ttl time.Duration) error
	ConsumeEmailCode(ctx context.Context, email, purpose, codeHash string) (bool, error)
	StoreSession(ctx context.Context, session AuthSession, ttl time.Duration) error
	DeleteSession(ctx context.Context, sessionID string) error
	StoreOAuthState(ctx context.Context, state string, value OAuthState, ttl time.Duration) error
	TakeOAuthState(ctx context.Context, state string) (OAuthState, bool, error)
}

// Mailer sends authentication email.
type Mailer interface {
	SendVerificationCode(ctx context.Context, email, code, purpose, locale string) error
}

// PasswordHasher hashes and verifies user passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) bool
}

// TokenIssuer creates and validates access tokens.
type TokenIssuer interface {
	Issue(subject AuthSubject, sessionID string, ttl time.Duration, now time.Time) (string, time.Time, error)
	Validate(token string) (AccessClaims, error)
}

// RandomSource creates cryptographically strong user-facing secrets.
type RandomSource interface {
	Digits(length int) (string, error)
	Token(bytes int) (string, error)
}

// OAuthProvider completes a configured OAuth2/OIDC flow.
type OAuthProvider interface {
	AuthURL(state, verifier string) string
	ExchangeProfile(ctx context.Context, code, verifier string) (OAuthProfile, error)
}

// OAuthRegistry returns configured providers by name.
type OAuthRegistry interface {
	Provider(name string) (OAuthProvider, bool)
}
