package setup

import (
	"context"
	"fmt"
	netmail "net/mail"
	"net/url"
	"strings"
	"time"
)

// Service owns first-run setup use cases.
type Service struct {
	repo   Repository
	mailer MailTester
	now    func() time.Time
}

// NewService creates a setup service with explicit dependencies.
func NewService(repo Repository, mailer MailTester) *Service {
	return &Service{repo: repo, mailer: mailer, now: time.Now}
}

// Status returns the current initialization state and setup sections.
func (s *Service) Status(ctx context.Context) (Status, error) {
	state, err := s.repo.GetState(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return statusFromState(state), nil
}

// TestEmail sends one test message with the submitted SMTP configuration.
func (s *Service) TestEmail(ctx context.Context, cmd TestEmailCommand) error {
	smtp, err := ValidateSMTPSettings(cmd.SMTP)
	if err != nil {
		return err
	}
	recipient := strings.TrimSpace(cmd.Recipient)
	if _, err := netmail.ParseAddress(recipient); err != nil {
		return invalidSMTP("recipient")
	}
	if err := s.mailer.SendSetupTestEmail(ctx, smtp, recipient, normalizeLocale(cmd.Locale)); err != nil {
		return fmt.Errorf("%w: %v", ErrEmailTestFailed, err)
	}
	return nil
}

// Complete stores initial system settings and marks first-run setup complete.
func (s *Service) Complete(ctx context.Context, cmd CompleteCommand) (Status, error) {
	state, err := s.repo.GetState(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if state.Initialized {
		return Status{}, ErrAlreadyCompleted
	}

	smtp, err := ValidateSMTPSettings(cmd.SMTP)
	if err != nil {
		return Status{}, err
	}
	oauth, err := ValidateOAuthSettings(cmd.OAuth)
	if err != nil {
		return Status{}, err
	}
	installation := normalizeInstallation(cmd.Installation)
	if cmd.TestEmail != "" {
		if err := s.TestEmail(ctx, TestEmailCommand{SMTP: smtp, Recipient: cmd.TestEmail, Locale: cmd.Locale}); err != nil {
			return Status{}, err
		}
	}

	now := cmd.Now
	if now.IsZero() {
		now = s.now()
	}
	if err := s.repo.SaveInitialSetup(ctx, installation, smtp, oauth, now.UTC()); err != nil {
		return Status{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	completedAt := now.UTC()
	return statusFromState(State{
		Initialized:     true,
		CompletedAt:     &completedAt,
		Installation:    installation,
		SMTP:            smtp,
		SMTPConfigured:  true,
		OAuth:           oauth,
		OAuthConfigured: oauth.Enabled,
	}), nil
}

// SaveSMTP updates the runtime email server settings after initialization.
func (s *Service) SaveSMTP(ctx context.Context, cmd SaveSMTPCommand) (Status, error) {
	smtp, err := ValidateSMTPSettings(cmd.SMTP)
	if err != nil {
		return Status{}, err
	}
	if cmd.TestEmail != "" {
		if err := s.TestEmail(ctx, TestEmailCommand{SMTP: smtp, Recipient: cmd.TestEmail, Locale: cmd.Locale}); err != nil {
			return Status{}, err
		}
	}
	now := cmd.Now
	if now.IsZero() {
		now = s.now()
	}
	if err := s.repo.SaveSMTPSettings(ctx, smtp, now.UTC()); err != nil {
		return Status{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return s.Status(ctx)
}

// SaveOAuth updates the runtime enterprise OAuth settings after initialization.
func (s *Service) SaveOAuth(ctx context.Context, cmd SaveOAuthCommand) (Status, error) {
	oauth, err := ValidateOAuthSettings(cmd.OAuth)
	if err != nil {
		return Status{}, err
	}
	now := cmd.Now
	if now.IsZero() {
		now = s.now()
	}
	if err := s.repo.SaveOAuthSettings(ctx, oauth, now.UTC()); err != nil {
		return Status{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return s.Status(ctx)
}

// ValidateSMTPSettings trims and validates submitted SMTP settings.
func ValidateSMTPSettings(input SMTPSettings) (SMTPSettings, error) {
	settings := SMTPSettings{
		Host:     strings.TrimSpace(input.Host),
		Port:     input.Port,
		Username: strings.TrimSpace(input.Username),
		Password: input.Password,
		From:     strings.TrimSpace(input.From),
		StartTLS: input.StartTLS,
	}
	if settings.Host == "" {
		return SMTPSettings{}, invalidSMTP("host")
	}
	if settings.Port <= 0 || settings.Port > 65535 {
		return SMTPSettings{}, invalidSMTP("port")
	}
	if _, err := netmail.ParseAddress(settings.From); err != nil {
		return SMTPSettings{}, invalidSMTP("from")
	}
	return settings, nil
}

// ValidateOAuthSettings trims and validates submitted enterprise OAuth settings.
func ValidateOAuthSettings(input OAuthSettings) (OAuthSettings, error) {
	settings := OAuthSettings{
		Enabled:      input.Enabled,
		Name:         strings.TrimSpace(input.Name),
		ClientID:     strings.TrimSpace(input.ClientID),
		ClientSecret: input.ClientSecret,
		AuthURL:      strings.TrimSpace(input.AuthURL),
		TokenURL:     strings.TrimSpace(input.TokenURL),
		UserInfoURL:  strings.TrimSpace(input.UserInfoURL),
		RedirectURL:  strings.TrimSpace(input.RedirectURL),
		Scopes:       normalizeScopes(input.Scopes),
	}
	if !settings.Enabled {
		if settings.Name == "" {
			settings.Name = "enterprise-oidc"
		}
		return settings, nil
	}
	if settings.Name == "" {
		return OAuthSettings{}, invalidOAuth("name")
	}
	if settings.ClientID == "" {
		return OAuthSettings{}, invalidOAuth("client_id")
	}
	for label, value := range map[string]string{
		"auth_url":     settings.AuthURL,
		"token_url":    settings.TokenURL,
		"userinfo_url": settings.UserInfoURL,
		"redirect_url": settings.RedirectURL,
	} {
		if value == "" {
			return OAuthSettings{}, invalidOAuth(label)
		}
		parsed, err := url.ParseRequestURI(value)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return OAuthSettings{}, invalidOAuth(label)
		}
	}
	return settings, nil
}

func statusFromState(state State) Status {
	smtp := PublicSMTPSettings{Configured: state.SMTPConfigured}
	if state.SMTPConfigured {
		smtp.Host = state.SMTP.Host
		smtp.Port = state.SMTP.Port
		smtp.Username = state.SMTP.Username
		smtp.From = state.SMTP.From
		smtp.StartTLS = state.SMTP.StartTLS
		smtp.PasswordSet = state.SMTP.Password != ""
	}
	oauth := PublicOAuthSettings{Configured: state.OAuthConfigured, Enabled: state.OAuth.Enabled}
	if state.OAuthConfigured || state.OAuth.Enabled {
		oauth.Name = state.OAuth.Name
		oauth.ClientID = state.OAuth.ClientID
		oauth.ClientSecretSet = state.OAuth.ClientSecret != ""
		oauth.AuthURL = state.OAuth.AuthURL
		oauth.TokenURL = state.OAuth.TokenURL
		oauth.UserInfoURL = state.OAuth.UserInfoURL
		oauth.RedirectURL = state.OAuth.RedirectURL
		oauth.Scopes = state.OAuth.Scopes
	}

	required := []string{}
	if !state.Initialized {
		required = append(required, "smtp")
	}
	return Status{
		Initialized:   state.Initialized,
		CompletedAt:   state.CompletedAt,
		Installation:  state.Installation,
		SMTP:          smtp,
		OAuth:         oauth,
		RequiredSteps: required,
		Steps: []Step{
			{Key: "system", Status: StepStatusDone},
			{Key: "smtp", Status: smtpStepStatus(state.SMTPConfigured)},
			{Key: "identity", Status: oauthStepStatus(state.OAuth.Enabled)},
			{Key: "realtime", Status: StepStatusPending},
			{Key: "ai", Status: StepStatusPending},
			{Key: "storage", Status: StepStatusPending},
		},
	}
}

func smtpStepStatus(done bool) string {
	if done {
		return StepStatusDone
	}
	return StepStatusCurrent
}

func oauthStepStatus(done bool) string {
	if done {
		return StepStatusDone
	}
	return StepStatusPending
}

func normalizeInstallation(input InstallationSettings) InstallationSettings {
	productName := strings.TrimSpace(input.ProductName)
	if productName == "" {
		productName = "Aura"
	}
	return InstallationSettings{
		ProductName:   productName,
		DefaultLocale: normalizeLocale(input.DefaultLocale),
	}
}

func normalizeScopes(scopes []string) []string {
	seen := make(map[string]struct{}, len(scopes))
	normalized := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		scope = strings.TrimSpace(scope)
		if scope == "" {
			continue
		}
		if _, ok := seen[scope]; ok {
			continue
		}
		seen[scope] = struct{}{}
		normalized = append(normalized, scope)
	}
	if len(normalized) == 0 {
		return []string{"openid", "email", "profile"}
	}
	return normalized
}

func normalizeLocale(locale string) string {
	switch locale {
	case "en-US":
		return "en-US"
	default:
		return "zh-CN"
	}
}
