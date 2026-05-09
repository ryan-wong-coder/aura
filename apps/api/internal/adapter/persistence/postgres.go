// Package persistence owns Ent-backed repositories and database lifecycle.
package persistence

import (
	"context"
	"fmt"

	"aura.local/aura/apps/api/internal/ent"
	"aura.local/aura/apps/api/internal/platform/config"

	_ "github.com/lib/pq"
)

// NewPostgresClient opens an Ent PostgreSQL client.
func NewPostgresClient(cfg config.DatabaseConfig) (*ent.Client, error) {
	if cfg.Driver != "postgres" {
		return nil, fmt.Errorf("unsupported database driver %q", cfg.Driver)
	}
	client, err := ent.Open("postgres", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	return client, nil
}

// Migrate creates or updates database schema for local development.
func Migrate(ctx context.Context, cfg config.DatabaseConfig) error {
	client, err := NewPostgresClient(cfg)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Schema.Create(ctx); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	return nil
}
