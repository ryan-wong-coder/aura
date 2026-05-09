package app

import (
	"context"
	"fmt"

	"aura.local/aura/apps/api/internal/adapter/persistence"
	"aura.local/aura/apps/api/internal/platform/buildinfo"
	"aura.local/aura/apps/api/internal/platform/config"
	"aura.local/aura/apps/api/internal/platform/lifecycle"

	"github.com/spf13/cobra"
)

// NewRootCommand creates the Aura CLI root command.
func NewRootCommand(info buildinfo.Info) *cobra.Command {
	var configPath string

	root := &cobra.Command{
		Use:   "aura",
		Short: "Aura enterprise office backend",
	}
	root.PersistentFlags().StringVar(&configPath, "config", "", "path to the Aura API config file")

	root.AddCommand(newServeCommand(info, &configPath))
	root.AddCommand(newMigrateCommand(&configPath))
	root.AddCommand(newConfigCommand(&configPath))
	root.AddCommand(newVersionCommand(info))

	return root
}

func newServeCommand(info buildinfo.Info, configPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the Aura API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			application, err := Compose(*configPath, info)
			if err != nil {
				return err
			}
			ctx, stop := lifecycle.WithShutdownSignals(context.Background())
			defer stop()
			return application.RunHTTP(ctx)
		},
	}
}

func newMigrateCommand(configPath *string) *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Run Aura database migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(*configPath)
			if err != nil {
				return err
			}
			if err := persistence.Migrate(cmd.Context(), cfg.Database); err != nil {
				return err
			}
			cmd.Println("database migrated")
			return nil
		},
	}
}

func newConfigCommand(configPath *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Configuration utilities",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "validate",
		Short: "Validate the Aura API config",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := config.Load(*configPath)
			if err != nil {
				return err
			}
			cmd.Println("config is valid")
			return nil
		},
	})
	return cmd
}

func newVersionCommand(info buildinfo.Info) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print build information",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Println(fmt.Sprintf("%s %s %s", info.Version, info.Commit, info.BuiltAt))
		},
	}
}
