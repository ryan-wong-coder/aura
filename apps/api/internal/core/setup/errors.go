// Package setup owns first-run installation configuration rules.
package setup

import (
	"errors"
	"fmt"
)

var (
	// ErrAlreadyCompleted means the first-run setup has already been finalized.
	ErrAlreadyCompleted = errors.New("setup already completed")
	// ErrInvalidSMTPConfig means the submitted SMTP settings are incomplete or malformed.
	ErrInvalidSMTPConfig = errors.New("setup invalid smtp config")
	// ErrInvalidOAuthConfig means the submitted enterprise OAuth settings are incomplete or malformed.
	ErrInvalidOAuthConfig = errors.New("setup invalid oauth config")
	// ErrEmailTestFailed means Aura could not send a test email with the submitted SMTP settings.
	ErrEmailTestFailed = errors.New("setup email test failed")
	// ErrUnavailable means setup state could not be loaded.
	ErrUnavailable = errors.New("setup unavailable")
)

// ErrorCode maps setup errors to stable API codes.
func ErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrAlreadyCompleted):
		return "setup_already_completed"
	case errors.Is(err, ErrInvalidSMTPConfig):
		return "setup_invalid_smtp"
	case errors.Is(err, ErrInvalidOAuthConfig):
		return "setup_invalid_oauth"
	case errors.Is(err, ErrEmailTestFailed):
		return "setup_email_test_failed"
	case errors.Is(err, ErrUnavailable):
		return "setup_unavailable"
	default:
		return "setup_unknown_error"
	}
}

func invalidSMTP(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidSMTPConfig, reason)
}

func invalidOAuth(reason string) error {
	return fmt.Errorf("%w: %s", ErrInvalidOAuthConfig, reason)
}
