// Package oauth owns generic OAuth2/OIDC provider integration.
package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"aura.local/aura/apps/api/internal/core/identity"
	"aura.local/aura/apps/api/internal/core/setup"
	"aura.local/aura/apps/api/internal/platform/config"

	"golang.org/x/oauth2"
)

// Registry stores configured OAuth providers by name.
type Registry struct {
	providers map[string]*Provider
}

// NewRegistry creates a provider registry.
func NewRegistry(cfg config.OAuthConfig) *Registry {
	providers := make(map[string]*Provider)
	for _, provider := range cfg.Providers {
		if provider.Name == "" || provider.ClientID == "" || provider.AuthURL == "" || provider.TokenURL == "" || provider.UserInfoURL == "" {
			continue
		}
		scopes := provider.Scopes
		if len(scopes) == 0 {
			scopes = []string{"openid", "email", "profile"}
		}
		providers[provider.Name] = &Provider{
			name:        provider.Name,
			userInfoURL: provider.UserInfoURL,
			config: oauth2.Config{
				ClientID:     provider.ClientID,
				ClientSecret: provider.ClientSecret,
				RedirectURL:  provider.RedirectURL,
				Scopes:       scopes,
				Endpoint: oauth2.Endpoint{
					AuthURL:  provider.AuthURL,
					TokenURL: provider.TokenURL,
				},
			},
		}
	}
	return &Registry{providers: providers}
}

// SettingsSource loads runtime enterprise OAuth settings.
type SettingsSource interface {
	LoadOAuthSettings(ctx context.Context) (setup.OAuthSettings, bool, error)
}

// DynamicRegistry resolves OAuth providers from runtime settings first.
type DynamicRegistry struct {
	source   SettingsSource
	fallback config.OAuthConfig
}

// NewDynamicRegistry creates a registry backed by runtime settings.
func NewDynamicRegistry(source SettingsSource, fallback config.OAuthConfig) *DynamicRegistry {
	return &DynamicRegistry{source: source, fallback: fallback}
}

// Provider returns a configured provider.
func (r *DynamicRegistry) Provider(name string) (identity.OAuthProvider, bool) {
	settings, ok, err := r.source.LoadOAuthSettings(context.Background())
	if err == nil && ok && settings.Enabled {
		provider := configFromSettings(settings)
		if provider.Name == name {
			return NewRegistry(config.OAuthConfig{Providers: []config.OAuthProviderConfig{provider}}).Provider(name)
		}
	}
	return NewRegistry(r.fallback).Provider(name)
}

// Provider returns a configured provider.
func (r *Registry) Provider(name string) (identity.OAuthProvider, bool) {
	provider, ok := r.providers[name]
	return provider, ok
}

func configFromSettings(settings setup.OAuthSettings) config.OAuthProviderConfig {
	return config.OAuthProviderConfig{
		Name:         settings.Name,
		ClientID:     settings.ClientID,
		ClientSecret: settings.ClientSecret,
		AuthURL:      settings.AuthURL,
		TokenURL:     settings.TokenURL,
		UserInfoURL:  settings.UserInfoURL,
		RedirectURL:  settings.RedirectURL,
		Scopes:       settings.Scopes,
	}
}

// Provider completes OAuth2 flows for one external provider.
type Provider struct {
	name        string
	userInfoURL string
	config      oauth2.Config
}

// AuthURL builds a provider authorization URL.
func (p *Provider) AuthURL(state, verifier string) string {
	return p.config.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.S256ChallengeOption(verifier),
	)
}

// ExchangeProfile exchanges an auth code and retrieves userinfo.
func (p *Provider) ExchangeProfile(ctx context.Context, code, verifier string) (identity.OAuthProfile, error) {
	token, err := p.config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return identity.OAuthProfile{}, err
	}
	client := p.config.Client(ctx, token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.userInfoURL, nil)
	if err != nil {
		return identity.OAuthProfile{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return identity.OAuthProfile{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return identity.OAuthProfile{}, fmt.Errorf("userinfo returned status %d", resp.StatusCode)
	}
	var raw struct {
		Subject       string `json:"sub"`
		ID            string `json:"id"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Login         string `json:"login"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return identity.OAuthProfile{}, err
	}
	subject := raw.Subject
	if subject == "" {
		subject = raw.ID
	}
	name := raw.Name
	if name == "" {
		name = raw.Login
	}
	return identity.OAuthProfile{
		Provider:      p.name,
		Subject:       subject,
		Email:         raw.Email,
		EmailVerified: raw.EmailVerified,
		DisplayName:   name,
	}, nil
}
