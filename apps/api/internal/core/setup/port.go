package setup

import (
	"context"
	"time"
)

// Repository persists installation settings.
type Repository interface {
	GetState(ctx context.Context) (State, error)
	LoadSMTPSettings(ctx context.Context) (SMTPSettings, bool, error)
	LoadOAuthSettings(ctx context.Context) (OAuthSettings, bool, error)
	SaveInitialSetup(ctx context.Context, installation InstallationSettings, smtp SMTPSettings, oauth OAuthSettings, now time.Time) error
	SaveSMTPSettings(ctx context.Context, smtp SMTPSettings, now time.Time) error
	SaveOAuthSettings(ctx context.Context, oauth OAuthSettings, now time.Time) error
}

// MailTester sends setup-time test emails with a submitted SMTP configuration.
type MailTester interface {
	SendSetupTestEmail(ctx context.Context, smtp SMTPSettings, recipient, locale string) error
}
