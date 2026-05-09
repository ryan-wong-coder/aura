package httpadapter_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	httpadapter "aura.local/aura/apps/api/internal/adapter/http"
	"aura.local/aura/apps/api/internal/core/identity"
	"aura.local/aura/apps/api/internal/platform/buildinfo"
	"aura.local/aura/apps/api/internal/platform/config"
	"aura.local/aura/apps/api/internal/platform/logging"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("auth routes", func() {
	It("refreshes a session and rotates the refresh cookie", func() {
		auth := &fakeAuthService{result: authResult()}
		app := httpadapter.New(httpadapter.Options{
			Build:  buildinfo.Info{Version: "test"},
			Config: testConfig(),
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
			Auth:   auth,
		})

		req := httptest.NewRequest("POST", "/api/v1/auth/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "aura_refresh", Value: "old-refresh"})
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(200))
		Expect(resp.Header.Get("Set-Cookie")).To(ContainSubstring("aura_refresh=new-refresh"))

		var body map[string]any
		Expect(json.NewDecoder(resp.Body).Decode(&body)).To(Succeed())
		Expect(body["access_token"]).To(Equal("access-token"))
	})

	It("returns stable auth error codes", func() {
		auth := &fakeAuthService{sessionErr: identity.ErrSessionRevoked}
		app := httpadapter.New(httpadapter.Options{
			Build:  buildinfo.Info{Version: "test"},
			Config: testConfig(),
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
			Auth:   auth,
		})

		req := httptest.NewRequest("GET", "/api/v1/auth/session", nil)
		req.Header.Set("Authorization", "Bearer access-token")
		resp, err := app.Test(req)
		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(401))

		var body struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		Expect(json.NewDecoder(resp.Body).Decode(&body)).To(Succeed())
		Expect(body.Error.Code).To(Equal("auth_session_revoked"))
	})
})

func testConfig() config.Config {
	return config.Config{
		Auth: config.AuthConfig{CookieName: "aura_refresh"},
		Web:  config.WebConfig{BaseURL: "http://127.0.0.1:5173"},
		Supported: config.SupportedConfig{
			Locales: []string{"zh-CN", "en-US"},
		},
	}
}

func authResult() identity.AuthResult {
	expiresAt := time.Now().Add(time.Hour)
	return identity.AuthResult{
		AccessToken:           "access-token",
		RefreshToken:          "new-refresh",
		AccessTokenExpiresAt:  expiresAt,
		RefreshTokenExpiresAt: expiresAt,
		Session: identity.SessionView{
			ID: "session_1", UserID: "user_1", TenantID: "tenant_1",
			Email: "owner@example.com", Name: "Owner", Role: "owner",
			ExpiresAt: expiresAt,
		},
	}
}

type fakeAuthService struct {
	result     identity.AuthResult
	sessionErr error
}

func (f *fakeAuthService) RequestEmailCode(ctx context.Context, email, purpose, locale string) error {
	return nil
}

func (f *fakeAuthService) Register(ctx context.Context, cmd identity.RegisterCommand) (identity.AuthResult, error) {
	return f.result, nil
}

func (f *fakeAuthService) LoginPassword(ctx context.Context, cmd identity.LoginPasswordCommand) (identity.AuthResult, error) {
	return f.result, nil
}

func (f *fakeAuthService) LoginEmailCode(ctx context.Context, cmd identity.LoginEmailCodeCommand) (identity.AuthResult, error) {
	return f.result, nil
}

func (f *fakeAuthService) OAuthStart(ctx context.Context, providerName string) (string, error) {
	return "https://identity.example.test/auth", nil
}

func (f *fakeAuthService) OAuthCallback(ctx context.Context, cmd identity.OAuthCallbackCommand) (identity.AuthResult, error) {
	return f.result, nil
}

func (f *fakeAuthService) Refresh(ctx context.Context, refreshToken string) (identity.AuthResult, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return identity.AuthResult{}, identity.ErrSessionUnavailable
	}
	return f.result, nil
}

func (f *fakeAuthService) Logout(ctx context.Context, refreshToken string) error {
	return nil
}

func (f *fakeAuthService) CurrentSession(ctx context.Context, accessToken string) (identity.SessionView, error) {
	if f.sessionErr != nil {
		return identity.SessionView{}, f.sessionErr
	}
	return f.result.Session, nil
}
