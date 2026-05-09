package app

import (
	"context"
	"fmt"
	"io"

	"aura.local/aura/apps/api/internal/adapter/cache"
	httpadapter "aura.local/aura/apps/api/internal/adapter/http"
	"aura.local/aura/apps/api/internal/adapter/mail"
	oauthadapter "aura.local/aura/apps/api/internal/adapter/oauth"
	"aura.local/aura/apps/api/internal/adapter/permission"
	"aura.local/aura/apps/api/internal/adapter/persistence"
	"aura.local/aura/apps/api/internal/adapter/security"
	"aura.local/aura/apps/api/internal/core/access"
	"aura.local/aura/apps/api/internal/core/identity"
	setupcore "aura.local/aura/apps/api/internal/core/setup"
	"aura.local/aura/apps/api/internal/ent"
	"aura.local/aura/apps/api/internal/platform/buildinfo"
	"aura.local/aura/apps/api/internal/platform/config"
	"aura.local/aura/apps/api/internal/platform/logging"
)

// Compose builds the application dependency graph by hand.
func Compose(configPath string, info buildinfo.Info) (*Application, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}

	logger := logging.New(cfg.Logging)
	entClient, err := persistence.NewPostgresClient(cfg.Database)
	if err != nil {
		return nil, err
	}
	hotStore, err := cache.New(context.Background(), cfg.Cache)
	if err != nil {
		entClient.Close()
		return nil, err
	}
	setupRepo := persistence.NewSetupRepository(entClient)
	setupService := setupcore.NewService(setupRepo, mail.NewSetupMailTester())
	authMailer := mail.NewDynamicSMTPMailer(setupRepo, cfg.SMTP)
	authOAuth := oauthadapter.NewDynamicRegistry(setupRepo, cfg.OAuth)
	authService, err := composeIdentity(cfg, entClient, hotStore, authMailer, authOAuth)
	if err != nil {
		hotStore.Close()
		entClient.Close()
		return nil, err
	}
	var accessService *access.Service
	closers := []io.Closer{hotStore, entClient}
	if cfg.Permission.Enabled {
		store, err := permission.NewSpiceDBStore(cfg.Permission)
		if err != nil {
			hotStore.Close()
			entClient.Close()
			return nil, err
		}
		closers = append([]io.Closer{store}, closers...)
		accessService = access.NewService(store)
		if cfg.Permission.BootstrapSchema {
			if err := accessService.BootstrapSchema(context.Background()); err != nil {
				for _, closer := range closers {
					_ = closer.Close()
				}
				return nil, err
			}
		}
	}
	httpApp := httpadapter.New(httpadapter.Options{
		Build:  info,
		Config: cfg,
		Logger: logger,
		Auth:   authService,
		Setup:  setupService,
		Access: accessService,
	})

	return &Application{
		config:  cfg,
		logger:  logger,
		http:    httpApp,
		build:   info,
		closers: closers,
	}, nil
}

func composeIdentity(cfg config.Config, entClient *ent.Client, hotStore identity.HotStore, mailer identity.Mailer, oauth identity.OAuthRegistry) (*identity.Service, error) {
	accessTTL, err := cfg.Auth.AccessTokenTTLDuration()
	if err != nil {
		return nil, err
	}
	refreshTTL, err := cfg.Auth.RefreshTokenTTLDuration()
	if err != nil {
		return nil, err
	}
	emailTTL, err := cfg.Auth.EmailCodeTTLDuration()
	if err != nil {
		return nil, err
	}
	emailWindow, err := cfg.Auth.EmailCodeWindowDuration()
	if err != nil {
		return nil, err
	}
	oauthTTL, err := cfg.Auth.OAuthStateTTLDuration()
	if err != nil {
		return nil, err
	}
	if cfg.Auth.JWTSecret == "" {
		return nil, fmt.Errorf("auth.jwt_secret is required")
	}

	return identity.NewService(
		persistence.NewIdentityRepository(entClient),
		hotStore,
		mailer,
		security.NewPasswordHasher(),
		security.NewTokenIssuer(cfg.Auth.JWTIssuer, cfg.Auth.JWTSecret),
		security.NewRandomSource(),
		oauth,
		identity.ServiceConfig{
			AccessTokenTTL:     accessTTL,
			RefreshTokenTTL:    refreshTTL,
			EmailCodeTTL:       emailTTL,
			EmailCodeRateLimit: cfg.Auth.EmailCodeRateLimit,
			EmailCodeWindow:    emailWindow,
			OAuthStateTTL:      oauthTTL,
		},
	), nil
}
