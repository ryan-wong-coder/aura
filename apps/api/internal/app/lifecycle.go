package app

import (
	"context"

	"github.com/gofiber/fiber/v3"
)

// RunHTTP starts the Fiber listener and shuts it down when ctx is cancelled.
func (a *Application) RunHTTP(ctx context.Context) error {
	defer a.Close()
	shutdownTimeout, err := a.config.HTTP.ShutdownTimeoutDuration()
	if err != nil {
		return err
	}

	a.logger.Info().Str("addr", a.config.HTTP.Addr()).Msg("starting HTTP server")
	return a.http.Listen(a.config.HTTP.Addr(), fiber.ListenConfig{
		GracefulContext: ctx,
		ShutdownTimeout: shutdownTimeout,
	})
}
