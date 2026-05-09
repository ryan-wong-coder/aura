package httpadapter

import (
	"context"
	"errors"

	"aura.local/aura/apps/api/internal/core/setup"

	"github.com/gofiber/fiber/v3"
)

// SetupService is the first-run setup use-case surface used by HTTP routes.
type SetupService interface {
	Status(ctx context.Context) (setup.Status, error)
	TestEmail(ctx context.Context, cmd setup.TestEmailCommand) error
	Complete(ctx context.Context, cmd setup.CompleteCommand) (setup.Status, error)
	SaveSMTP(ctx context.Context, cmd setup.SaveSMTPCommand) (setup.Status, error)
	SaveOAuth(ctx context.Context, cmd setup.SaveOAuthCommand) (setup.Status, error)
}

type setupHandler struct {
	setup SetupService
}

func registerSetupRoutes(v1 fiber.Router, setupService SetupService) {
	if setupService == nil {
		return
	}
	h := setupHandler{setup: setupService}
	group := v1.Group("/setup")
	group.Get("/status", h.status)
	group.Post("/email/test", h.testEmail)
	group.Post("/email", h.saveEmail)
	group.Post("/oauth", h.saveOAuth)
	group.Post("/complete", h.complete)
}

func (h setupHandler) status(c fiber.Ctx) error {
	status, err := h.setup.Status(c.Context())
	if err != nil {
		return setupError(err)
	}
	return c.JSON(status)
}

type smtpBody struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
	StartTLS bool   `json:"start_tls"`
}

type testEmailBody struct {
	SMTP      smtpBody `json:"smtp"`
	Recipient string   `json:"recipient"`
	Locale    string   `json:"locale"`
}

func (h setupHandler) testEmail(c fiber.Ctx) error {
	var body testEmailBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	if err := h.setup.TestEmail(c.Context(), setup.TestEmailCommand{
		SMTP:      smtpFromBody(body.SMTP),
		Recipient: body.Recipient,
		Locale:    body.Locale,
	}); err != nil {
		return setupError(err)
	}
	return c.JSON(fiber.Map{"status": "sent"})
}

type saveEmailBody struct {
	SMTP      smtpBody `json:"smtp"`
	TestEmail string   `json:"test_email"`
	Locale    string   `json:"locale"`
}

func (h setupHandler) saveEmail(c fiber.Ctx) error {
	var body saveEmailBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	status, err := h.setup.SaveSMTP(c.Context(), setup.SaveSMTPCommand{
		SMTP:      smtpFromBody(body.SMTP),
		TestEmail: body.TestEmail,
		Locale:    body.Locale,
	})
	if err != nil {
		return setupError(err)
	}
	return c.JSON(status)
}

type completeSetupBody struct {
	ProductName   string    `json:"product_name"`
	DefaultLocale string    `json:"default_locale"`
	SMTP          smtpBody  `json:"smtp"`
	OAuth         oauthBody `json:"oauth"`
	TestEmail     string    `json:"test_email"`
	Locale        string    `json:"locale"`
}

func (h setupHandler) complete(c fiber.Ctx) error {
	var body completeSetupBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	status, err := h.setup.Complete(c.Context(), setup.CompleteCommand{
		Installation: setup.InstallationSettings{
			ProductName:   body.ProductName,
			DefaultLocale: body.DefaultLocale,
		},
		SMTP:      smtpFromBody(body.SMTP),
		OAuth:     oauthFromBody(body.OAuth),
		TestEmail: body.TestEmail,
		Locale:    body.Locale,
	})
	if err != nil {
		return setupError(err)
	}
	return c.JSON(status)
}

type oauthBody struct {
	Enabled      bool     `json:"enabled"`
	Name         string   `json:"name"`
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	AuthURL      string   `json:"auth_url"`
	TokenURL     string   `json:"token_url"`
	UserInfoURL  string   `json:"userinfo_url"`
	RedirectURL  string   `json:"redirect_url"`
	Scopes       []string `json:"scopes"`
}

type saveOAuthBody struct {
	OAuth oauthBody `json:"oauth"`
}

func (h setupHandler) saveOAuth(c fiber.Ctx) error {
	var body saveOAuthBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	status, err := h.setup.SaveOAuth(c.Context(), setup.SaveOAuthCommand{OAuth: oauthFromBody(body.OAuth)})
	if err != nil {
		return setupError(err)
	}
	return c.JSON(status)
}

func smtpFromBody(body smtpBody) setup.SMTPSettings {
	return setup.SMTPSettings{
		Host:     body.Host,
		Port:     body.Port,
		Username: body.Username,
		Password: body.Password,
		From:     body.From,
		StartTLS: body.StartTLS,
	}
}

func oauthFromBody(body oauthBody) setup.OAuthSettings {
	return setup.OAuthSettings{
		Enabled:      body.Enabled,
		Name:         body.Name,
		ClientID:     body.ClientID,
		ClientSecret: body.ClientSecret,
		AuthURL:      body.AuthURL,
		TokenURL:     body.TokenURL,
		UserInfoURL:  body.UserInfoURL,
		RedirectURL:  body.RedirectURL,
		Scopes:       body.Scopes,
	}
}

func setupError(err error) error {
	status := fiber.StatusBadRequest
	switch {
	case errors.Is(err, setup.ErrAlreadyCompleted):
		status = fiber.StatusConflict
	case errors.Is(err, setup.ErrInvalidSMTPConfig):
		status = fiber.StatusUnprocessableEntity
	case errors.Is(err, setup.ErrInvalidOAuthConfig):
		status = fiber.StatusUnprocessableEntity
	case errors.Is(err, setup.ErrEmailTestFailed):
		status = fiber.StatusBadGateway
	case errors.Is(err, setup.ErrUnavailable):
		status = fiber.StatusServiceUnavailable
	default:
		status = fiber.StatusInternalServerError
	}
	return fiber.NewError(status, setup.ErrorCode(err))
}
