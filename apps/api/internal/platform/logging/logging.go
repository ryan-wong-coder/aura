// Package logging builds the process logger.
package logging

import (
	"io"
	"os"
	"strings"
	"time"

	"aura.local/aura/apps/api/internal/platform/config"

	"github.com/natefinch/lumberjack"
	"github.com/rs/zerolog"
)

// New creates a configured zerolog logger.
func New(cfg config.LoggingConfig) zerolog.Logger {
	level, err := zerolog.ParseLevel(strings.ToLower(cfg.Level))
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	var writer io.Writer = os.Stdout
	if strings.EqualFold(cfg.Format, "console") {
		writer = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	}

	if cfg.FilePath != "" {
		rotatingFile := &lumberjack.Logger{
			Filename:   cfg.FilePath,
			MaxSize:    cfg.MaxSizeMB,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAgeDays,
			Compress:   cfg.Compress,
		}
		writer = io.MultiWriter(writer, rotatingFile)
	}

	return zerolog.New(writer).With().Timestamp().Str("component", "aura-api").Logger()
}
