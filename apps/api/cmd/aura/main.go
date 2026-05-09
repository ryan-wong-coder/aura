package main

import (
	"os"

	"aura.local/aura/apps/api/internal/app"
	"aura.local/aura/apps/api/internal/platform/buildinfo"
)

var (
	version = "dev"
	commit  = "local"
	builtAt = "unknown"
)

func main() {
	info := buildinfo.Info{
		Version: version,
		Commit:  commit,
		BuiltAt: builtAt,
	}

	if err := app.NewRootCommand(info).Execute(); err != nil {
		os.Exit(1)
	}
}
