package identity

import "errors"

var (
	// ErrInvalidCredentials means the supplied login proof does not match an account.
	ErrInvalidCredentials = errors.New("auth_invalid_credentials")
	// ErrInvalidOrExpiredCode means the email verification code is absent, expired, or wrong.
	ErrInvalidOrExpiredCode = errors.New("auth_invalid_or_expired_code")
	// ErrEmailNotVerified means the account exists but cannot login until email verification succeeds.
	ErrEmailNotVerified = errors.New("auth_email_not_verified")
	// ErrSessionRevoked means the session was explicitly revoked by logout or an administrator.
	ErrSessionRevoked = errors.New("auth_session_revoked")
	// ErrSessionUnavailable means the session cannot be found or has expired.
	ErrSessionUnavailable = errors.New("auth_session_unavailable")
	// ErrOAuthStateInvalid means an OAuth callback did not match a known state.
	ErrOAuthStateInvalid = errors.New("auth_oauth_state_invalid")
	// ErrOAuthProfileUnverified means the provider did not return a verified email address.
	ErrOAuthProfileUnverified = errors.New("auth_oauth_profile_unverified")
	// ErrRateLimited means the client exceeded an authentication limit.
	ErrRateLimited = errors.New("auth_rate_limited")
	// ErrEmailAlreadyExists means a registration attempted to reuse an existing account email.
	ErrEmailAlreadyExists = errors.New("auth_email_already_exists")
	// ErrWeakPassword means the submitted password violates the local password policy.
	ErrWeakPassword = errors.New("auth_weak_password")
)

// ErrorCode converts known identity errors into stable API error codes.
func ErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		return "auth_invalid_credentials"
	case errors.Is(err, ErrInvalidOrExpiredCode):
		return "auth_invalid_or_expired_code"
	case errors.Is(err, ErrEmailNotVerified):
		return "auth_email_not_verified"
	case errors.Is(err, ErrSessionRevoked):
		return "auth_session_revoked"
	case errors.Is(err, ErrSessionUnavailable):
		return "auth_session_unavailable"
	case errors.Is(err, ErrOAuthStateInvalid):
		return "auth_oauth_state_invalid"
	case errors.Is(err, ErrOAuthProfileUnverified):
		return "auth_oauth_profile_unverified"
	case errors.Is(err, ErrRateLimited):
		return "auth_rate_limited"
	case errors.Is(err, ErrEmailAlreadyExists):
		return "auth_email_already_exists"
	case errors.Is(err, ErrWeakPassword):
		return "auth_weak_password"
	default:
		return "internal_error"
	}
}
