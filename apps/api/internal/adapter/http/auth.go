package httpadapter

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"aura.local/aura/apps/api/internal/core/identity"
	"aura.local/aura/apps/api/internal/platform/config"

	"github.com/gofiber/fiber/v3"
)

// AuthService is the identity use-case surface used by HTTP routes.
type AuthService interface {
	RequestEmailCode(ctx context.Context, email, purpose, locale string) error
	Register(ctx context.Context, cmd identity.RegisterCommand) (identity.AuthResult, error)
	LoginPassword(ctx context.Context, cmd identity.LoginPasswordCommand) (identity.AuthResult, error)
	LoginEmailCode(ctx context.Context, cmd identity.LoginEmailCodeCommand) (identity.AuthResult, error)
	OAuthStart(ctx context.Context, providerName string) (string, error)
	OAuthCallback(ctx context.Context, cmd identity.OAuthCallbackCommand) (identity.AuthResult, error)
	Refresh(ctx context.Context, refreshToken string) (identity.AuthResult, error)
	Logout(ctx context.Context, refreshToken string) error
	CurrentSession(ctx context.Context, accessToken string) (identity.SessionView, error)
}

type authHandler struct {
	auth AuthService
	cfg  config.Config
}

func registerAuthRoutes(v1 fiber.Router, auth AuthService, cfg config.Config) {
	if auth == nil {
		return
	}
	h := authHandler{auth: auth, cfg: cfg}
	group := v1.Group("/auth")
	group.Post("/email-code/request", h.requestEmailCode)
	group.Post("/register", h.register)
	group.Post("/login/password", h.loginPassword)
	group.Post("/login/email-code", h.loginEmailCode)
	group.Get("/oauth/:provider/start", h.oauthStart)
	group.Get("/oauth/:provider/callback", h.oauthCallback)
	group.Post("/refresh", h.refresh)
	group.Post("/logout", h.logout)
	group.Get("/session", h.session)
}

type requestEmailCodeBody struct {
	Email   string `json:"email"`
	Purpose string `json:"purpose"`
	Locale  string `json:"locale"`
}

func (h authHandler) requestEmailCode(c fiber.Ctx) error {
	var body requestEmailCodeBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	if err := h.auth.RequestEmailCode(c.Context(), body.Email, body.Purpose, body.Locale); err != nil {
		return authError(err)
	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "sent"})
}

type registerBody struct {
	Email      string `json:"email"`
	Code       string `json:"code"`
	Password   string `json:"password"`
	Name       string `json:"name"`
	TenantName string `json:"tenant_name"`
}

func (h authHandler) register(c fiber.Ctx) error {
	var body registerBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	result, err := h.auth.Register(c.Context(), identity.RegisterCommand{
		Email: body.Email, Code: body.Code, Password: body.Password,
		Name: body.Name, TenantName: body.TenantName,
		UserAgent: c.Get("User-Agent"), IPAddress: c.IP(),
	})
	if err != nil {
		return authError(err)
	}
	h.setRefreshCookie(c, result)
	return c.JSON(authResponse(result))
}

type passwordLoginBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h authHandler) loginPassword(c fiber.Ctx) error {
	var body passwordLoginBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	result, err := h.auth.LoginPassword(c.Context(), identity.LoginPasswordCommand{
		Email: body.Email, Password: body.Password,
		UserAgent: c.Get("User-Agent"), IPAddress: c.IP(),
	})
	if err != nil {
		return authError(err)
	}
	h.setRefreshCookie(c, result)
	return c.JSON(authResponse(result))
}

type codeLoginBody struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

func (h authHandler) loginEmailCode(c fiber.Ctx) error {
	var body codeLoginBody
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_json")
	}
	result, err := h.auth.LoginEmailCode(c.Context(), identity.LoginEmailCodeCommand{
		Email: body.Email, Code: body.Code,
		UserAgent: c.Get("User-Agent"), IPAddress: c.IP(),
	})
	if err != nil {
		return authError(err)
	}
	h.setRefreshCookie(c, result)
	return c.JSON(authResponse(result))
}

func (h authHandler) oauthStart(c fiber.Ctx) error {
	location, err := h.auth.OAuthStart(c.Context(), c.Params("provider"))
	if err != nil {
		return authError(err)
	}
	return c.Redirect().To(location)
}

func (h authHandler) oauthCallback(c fiber.Ctx) error {
	result, err := h.auth.OAuthCallback(c.Context(), identity.OAuthCallbackCommand{
		Provider:  c.Params("provider"),
		State:     c.Query("state"),
		Code:      c.Query("code"),
		UserAgent: c.Get("User-Agent"),
		IPAddress: c.IP(),
	})
	redirectURL := h.callbackURL(err)
	if err != nil {
		return c.Redirect().To(redirectURL)
	}
	h.setRefreshCookie(c, result)
	return c.Redirect().To(redirectURL)
}

func (h authHandler) refresh(c fiber.Ctx) error {
	result, err := h.auth.Refresh(c.Context(), c.Cookies(h.cfg.Auth.CookieName))
	if err != nil {
		h.clearRefreshCookie(c)
		return authError(err)
	}
	h.setRefreshCookie(c, result)
	return c.JSON(authResponse(result))
}

func (h authHandler) logout(c fiber.Ctx) error {
	if err := h.auth.Logout(c.Context(), c.Cookies(h.cfg.Auth.CookieName)); err != nil {
		return authError(err)
	}
	h.clearRefreshCookie(c)
	return c.JSON(fiber.Map{"status": "logged_out"})
}

func (h authHandler) session(c fiber.Ctx) error {
	session, err := h.auth.CurrentSession(c.Context(), bearerToken(c.Get("Authorization")))
	if err != nil {
		return authError(err)
	}
	return c.JSON(fiber.Map{"session": session})
}

func (h authHandler) setRefreshCookie(c fiber.Ctx, result identity.AuthResult) {
	maxAge := int(time.Until(result.RefreshTokenExpiresAt).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}
	c.Cookie(&fiber.Cookie{
		Name:     h.cfg.Auth.CookieName,
		Value:    result.RefreshToken,
		Path:     "/api/v1/auth",
		HTTPOnly: true,
		Secure:   h.cfg.Auth.CookieSecure,
		SameSite: "Lax",
		Expires:  result.RefreshTokenExpiresAt,
		MaxAge:   maxAge,
	})
}

func (h authHandler) clearRefreshCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     h.cfg.Auth.CookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		HTTPOnly: true,
		Secure:   h.cfg.Auth.CookieSecure,
		SameSite: "Lax",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})
}

func (h authHandler) callbackURL(err error) string {
	base := strings.TrimRight(h.cfg.Web.BaseURL, "/")
	if base == "" {
		base = "http://127.0.0.1:5173"
	}
	u, parseErr := url.Parse(base + "/auth/callback")
	if parseErr != nil {
		return "/auth/callback"
	}
	q := u.Query()
	if err != nil {
		q.Set("status", "error")
		q.Set("code", identity.ErrorCode(err))
	} else {
		q.Set("status", "success")
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func authResponse(result identity.AuthResult) fiber.Map {
	return fiber.Map{
		"access_token": result.AccessToken,
		"expires_at":   result.AccessTokenExpiresAt,
		"session":      result.Session,
	}
}

func authError(err error) error {
	status := fiber.StatusBadRequest
	switch {
	case errors.Is(err, identity.ErrInvalidCredentials),
		errors.Is(err, identity.ErrInvalidOrExpiredCode),
		errors.Is(err, identity.ErrEmailNotVerified):
		status = fiber.StatusUnauthorized
	case errors.Is(err, identity.ErrSessionRevoked),
		errors.Is(err, identity.ErrSessionUnavailable):
		status = fiber.StatusUnauthorized
	case errors.Is(err, identity.ErrOAuthStateInvalid),
		errors.Is(err, identity.ErrOAuthProfileUnverified):
		status = fiber.StatusUnauthorized
	case errors.Is(err, identity.ErrRateLimited):
		status = fiber.StatusTooManyRequests
	case errors.Is(err, identity.ErrEmailAlreadyExists):
		status = fiber.StatusConflict
	case errors.Is(err, identity.ErrWeakPassword):
		status = fiber.StatusUnprocessableEntity
	default:
		status = fiber.StatusInternalServerError
	}
	return fiber.NewError(status, identity.ErrorCode(err))
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}
