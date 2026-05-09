package identity

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/mail"
	"strings"
	"unicode"
)

// NormalizeEmail returns a canonical email suitable for uniqueness checks.
func NormalizeEmail(email string) (string, error) {
	parsed, err := mail.ParseAddress(strings.TrimSpace(email))
	if err != nil {
		return "", err
	}
	return strings.ToLower(parsed.Address), nil
}

// ValidatePassword enforces the v1 password policy.
func ValidatePassword(password string) error {
	if len(password) < 10 {
		return ErrWeakPassword
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		hasLetter = hasLetter || unicode.IsLetter(r)
		hasDigit = hasDigit || unicode.IsDigit(r)
	}
	if !hasLetter || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}

// HashProof creates a stable hash for refresh tokens and email codes.
func HashProof(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// EqualProof compares two proof hashes without data-dependent short-circuiting.
func EqualProof(expected, actual string) bool {
	return subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) == 1
}

// TenantNameFromEmail derives a reasonable default tenant name for OAuth-first users.
func TenantNameFromEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[1] == "" {
		return "Aura Workspace"
	}
	domain := strings.Split(parts[1], ".")[0]
	if domain == "" {
		return "Aura Workspace"
	}
	return strings.ToUpper(domain[:1]) + domain[1:] + " Workspace"
}
