package identity

import "time"

const (
	// SessionStatusActive marks a usable session.
	SessionStatusActive = "active"
	// SessionStatusRevoked marks a session invalidated by logout or administration.
	SessionStatusRevoked = "revoked"

	// MembershipRoleOwner is the initial role created during self-service registration.
	MembershipRoleOwner = "owner"
	// MembershipStatusActive marks an active tenant membership.
	MembershipStatusActive = "active"

	// EmailCodePurposeRegister verifies a new registration email.
	EmailCodePurposeRegister = "register"
	// EmailCodePurposeLogin verifies a passwordless email login.
	EmailCodePurposeLogin = "login"
)

// AuthSubject is the user/tenant identity proven by a login flow.
type AuthSubject struct {
	UserID      string
	TenantID    string
	Email       string
	DisplayName string
	Role        string
}

// AuthSession stores server-side login session state.
type AuthSession struct {
	ID               string
	UserID           string
	TenantID         string
	RefreshTokenHash string
	Status           string
	UserAgent        string
	IPAddress        string
	ExpiresAt        time.Time
	CreatedAt        time.Time
	LastSeenAt       time.Time
	RevokedAt        *time.Time
}

// SessionView is safe for frontend display.
type SessionView struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	TenantID  string    `json:"tenant_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
}

// AuthResult is returned by login-like flows.
type AuthResult struct {
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
	Session               SessionView
}

// OAuthProfile is the normalized profile returned by a provider.
type OAuthProfile struct {
	Provider      string
	Subject       string
	Email         string
	EmailVerified bool
	DisplayName   string
}

// OAuthState stores the data needed to complete an OAuth callback.
type OAuthState struct {
	Provider string `json:"provider"`
	Verifier string `json:"verifier"`
}

// AccessClaims are the trusted claims extracted from an access token.
type AccessClaims struct {
	SessionID string
	UserID    string
	TenantID  string
	Email     string
	Role      string
	ExpiresAt time.Time
}
