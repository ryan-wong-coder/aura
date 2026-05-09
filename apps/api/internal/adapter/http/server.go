// Package httpadapter owns Fiber routing and HTTP error mapping.
package httpadapter

import (
	"errors"

	"aura.local/aura/apps/api/internal/platform/buildinfo"
	"aura.local/aura/apps/api/internal/platform/config"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/rs/zerolog"
)

// Options contains dependencies for the HTTP adapter.
type Options struct {
	Build  buildinfo.Info
	Config config.Config
	Logger zerolog.Logger
	Auth   AuthService
	Setup  SetupService
	Access AccessService
}

// New creates the Fiber application.
func New(opts Options) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "aura-api",
		ErrorHandler: func(c fiber.Ctx, err error) error {
			status := fiber.StatusInternalServerError
			code := "internal_error"

			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				status = fiberErr.Code
				if fiberErr.Message != "" {
					code = fiberErr.Message
				} else {
					code = "http_error"
				}
			}

			if status >= fiber.StatusInternalServerError {
				opts.Logger.Error().Err(err).Int("status", status).Str("path", c.Path()).Msg("request failed")
			} else {
				opts.Logger.Warn().Err(err).Int("status", status).Str("path", c.Path()).Msg("request rejected")
			}
			return c.Status(status).JSON(fiber.Map{
				"error": fiber.Map{
					"code":   code,
					"status": status,
				},
			})
		},
	})

	if opts.Config.Web.BaseURL != "" {
		app.Use(cors.New(cors.Config{
			AllowOrigins:     []string{opts.Config.Web.BaseURL},
			AllowHeaders:     []string{"Authorization", "Content-Type"},
			AllowMethods:     []string{"GET", "POST", "OPTIONS"},
			AllowCredentials: true,
		}))
	}

	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "aura-api",
		})
	})

	api := app.Group("/api")
	v1 := api.Group("/v1")
	v1.Get("/system/info", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"build":   opts.Build,
			"locales": opts.Config.Supported.Locales,
			"realtime": fiber.Map{
				"enabled": opts.Config.Realtime.Endpoint != "",
			},
		})
	})
	registerAuthRoutes(v1, opts.Auth, opts.Config)
	registerSetupRoutes(v1, opts.Setup)
	if opts.Config.Permission.DevHTTPAPIEnabled {
		registerAccessRoutes(v1, opts.Access)
	}

	return app
}
