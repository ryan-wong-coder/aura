// Package buildinfo contains build metadata injected by the CLI entrypoint.
package buildinfo

// Info describes the currently running Aura API build.
type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	BuiltAt string `json:"built_at"`
}
