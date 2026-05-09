package setup_test

import (
	"context"
	"errors"
	"time"

	"aura.local/aura/apps/api/internal/core/setup"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("setup service", func() {
	It("reports an uninitialized installation with SMTP as required", func() {
		service := setup.NewService(&fakeSetupRepo{}, &fakeSetupMailer{})

		status, err := service.Status(context.Background())

		Expect(err).NotTo(HaveOccurred())
		Expect(status.Initialized).To(BeFalse())
		Expect(status.RequiredSteps).To(ContainElement("smtp"))
		Expect(status.Steps[1].Key).To(Equal("smtp"))
		Expect(status.Steps[1].Status).To(Equal(setup.StepStatusCurrent))
	})

	It("validates SMTP settings before saving setup", func() {
		service := setup.NewService(&fakeSetupRepo{}, &fakeSetupMailer{})

		_, err := service.Complete(context.Background(), setup.CompleteCommand{
			Installation: setup.InstallationSettings{ProductName: "Aura", DefaultLocale: "zh-CN"},
			SMTP:         setup.SMTPSettings{Host: "", Port: 1025, From: "Aura <no-reply@aura.local>"},
		})

		Expect(err).To(MatchError(ContainSubstring("setup invalid smtp config")))
	})

	It("sends an optional test email and stores normalized setup state", func() {
		repo := &fakeSetupRepo{}
		mailer := &fakeSetupMailer{}
		service := setup.NewService(repo, mailer)
		now := time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC)

		status, err := service.Complete(context.Background(), setup.CompleteCommand{
			Installation: setup.InstallationSettings{ProductName: " Aura ", DefaultLocale: "en-US"},
			SMTP: setup.SMTPSettings{
				Host: " smtp.example.com ", Port: 587, Username: " user ",
				Password: "secret", From: "Aura <no-reply@example.com>", StartTLS: true,
			},
			TestEmail: "admin@example.com",
			Locale:    "en-US",
			Now:       now,
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(status.Initialized).To(BeTrue())
		Expect(status.SMTP.Host).To(Equal("smtp.example.com"))
		Expect(status.SMTP.PasswordSet).To(BeTrue())
		Expect(repo.state.Initialized).To(BeTrue())
		Expect(mailer.recipient).To(Equal("admin@example.com"))
	})

	It("does not complete setup twice", func() {
		completedAt := time.Now()
		service := setup.NewService(&fakeSetupRepo{state: setup.State{Initialized: true, CompletedAt: &completedAt}}, &fakeSetupMailer{})

		_, err := service.Complete(context.Background(), setup.CompleteCommand{
			SMTP: setup.SMTPSettings{Host: "smtp.example.com", Port: 587, From: "Aura <no-reply@example.com>"},
		})

		Expect(errors.Is(err, setup.ErrAlreadyCompleted)).To(BeTrue())
	})

	It("updates SMTP settings after initialization", func() {
		completedAt := time.Now()
		repo := &fakeSetupRepo{state: setup.State{
			Initialized:  true,
			CompletedAt:  &completedAt,
			Installation: setup.InstallationSettings{ProductName: "Aura", DefaultLocale: "zh-CN"},
		}}
		service := setup.NewService(repo, &fakeSetupMailer{})

		status, err := service.SaveSMTP(context.Background(), setup.SaveSMTPCommand{
			SMTP: setup.SMTPSettings{Host: "smtp.qq.com", Port: 587, Username: "owner@example.com", Password: "secret", From: "Aura <owner@example.com>", StartTLS: true},
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(status.Initialized).To(BeTrue())
		Expect(status.SMTP.Host).To(Equal("smtp.qq.com"))
		Expect(status.SMTP.PasswordSet).To(BeTrue())
		Expect(repo.state.SMTP.Host).To(Equal("smtp.qq.com"))
	})

	It("validates and updates enterprise OAuth settings", func() {
		repo := &fakeSetupRepo{}
		service := setup.NewService(repo, &fakeSetupMailer{})

		status, err := service.SaveOAuth(context.Background(), setup.SaveOAuthCommand{
			OAuth: setup.OAuthSettings{
				Enabled:     true,
				Name:        "enterprise-oidc",
				ClientID:    "client-id",
				AuthURL:     "https://id.example.com/oauth2/authorize",
				TokenURL:    "https://id.example.com/oauth2/token",
				UserInfoURL: "https://id.example.com/oauth2/userinfo",
				RedirectURL: "https://aura.example.com/api/v1/auth/oauth/enterprise-oidc/callback",
			},
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(status.OAuth.Enabled).To(BeTrue())
		Expect(status.OAuth.ClientSecretSet).To(BeFalse())
		Expect(status.OAuth.Scopes).To(Equal([]string{"openid", "email", "profile"}))
		Expect(status.Steps[2].Status).To(Equal(setup.StepStatusDone))
	})

	It("rejects enabled OAuth settings without required endpoints", func() {
		service := setup.NewService(&fakeSetupRepo{}, &fakeSetupMailer{})

		_, err := service.SaveOAuth(context.Background(), setup.SaveOAuthCommand{
			OAuth: setup.OAuthSettings{Enabled: true, Name: "enterprise-oidc", ClientID: "client-id"},
		})

		Expect(errors.Is(err, setup.ErrInvalidOAuthConfig)).To(BeTrue())
	})
})

type fakeSetupRepo struct {
	state setup.State
}

func (f *fakeSetupRepo) GetState(ctx context.Context) (setup.State, error) {
	if f.state.Installation.ProductName == "" {
		f.state.Installation = setup.InstallationSettings{ProductName: "Aura", DefaultLocale: "zh-CN"}
	}
	return f.state, nil
}

func (f *fakeSetupRepo) LoadSMTPSettings(ctx context.Context) (setup.SMTPSettings, bool, error) {
	return f.state.SMTP, f.state.SMTPConfigured, nil
}

func (f *fakeSetupRepo) LoadOAuthSettings(ctx context.Context) (setup.OAuthSettings, bool, error) {
	return f.state.OAuth, f.state.OAuthConfigured, nil
}

func (f *fakeSetupRepo) SaveInitialSetup(ctx context.Context, installation setup.InstallationSettings, smtp setup.SMTPSettings, oauth setup.OAuthSettings, now time.Time) error {
	completedAt := now
	f.state = setup.State{
		Initialized:     true,
		CompletedAt:     &completedAt,
		Installation:    installation,
		SMTP:            smtp,
		SMTPConfigured:  true,
		OAuth:           oauth,
		OAuthConfigured: oauth.Enabled,
	}
	return nil
}

func (f *fakeSetupRepo) SaveSMTPSettings(ctx context.Context, smtp setup.SMTPSettings, now time.Time) error {
	f.state.SMTP = smtp
	f.state.SMTPConfigured = true
	return nil
}

func (f *fakeSetupRepo) SaveOAuthSettings(ctx context.Context, oauth setup.OAuthSettings, now time.Time) error {
	f.state.OAuth = oauth
	f.state.OAuthConfigured = oauth.Enabled
	return nil
}

type fakeSetupMailer struct {
	recipient string
}

func (f *fakeSetupMailer) SendSetupTestEmail(ctx context.Context, smtp setup.SMTPSettings, recipient, locale string) error {
	f.recipient = recipient
	return nil
}
