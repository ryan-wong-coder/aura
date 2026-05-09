package app

import (
	"io"

	"aura.local/aura/apps/api/internal/platform/buildinfo"
	"aura.local/aura/apps/api/internal/platform/config"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"
)

// Application is the assembled Aura API process.
type Application struct {
	config  Config
	logger  zerolog.Logger
	http    *fiber.App
	build   buildinfo.Info
	closers []io.Closer
}

// Config aliases the platform config at the composition boundary.
type Config = config.Config

// HTTP returns the assembled Fiber application for tests and lifecycle runners.
func (a *Application) HTTP() *fiber.App {
	return a.http
}

// Close releases application resources.
func (a *Application) Close() error {
	var closeErr error
	for _, closer := range a.closers {
		if err := closer.Close(); err != nil && closeErr == nil {
			closeErr = err
		}
	}
	return closeErr
}
