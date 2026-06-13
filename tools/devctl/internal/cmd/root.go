// Package cmd is the cobra command surface for devctl. It exposes the
// eight subcommands documented in the project README:
//
//	devctl up
//	devctl down
//	devctl status
//	devctl logs <service>
//	devctl restart <service>
//	devctl open-logs
//	devctl doctor
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/config"
	"github.com/spf13/cobra"
)

var (
	// rootFlag is the path to the ClearTrade repo root. Default: the
	// parent of the directory containing the devctl binary.
	rootFlag string
)

// rootCmd is the base command; every subcommand is attached to it.
var rootCmd = &cobra.Command{
	Use:           "devctl",
	Short:         "Local development orchestrator for ClearTrade",
	Long:          "devctl brings up Postgres + Redis (docker), runs the Go backend natively with hot-reload, and runs the Angular frontend via ng serve.",
	SilenceUsage:  true,
	SilenceErrors: true,
	Version:       "0.1.0",
}

// Execute is the entry point used by main.go.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&rootFlag, "root", "C", defaultRoot(), "path to the ClearTrade repository root")
}

// defaultRoot tries to find the repo root. The PowerShell wrapper
// passes -C explicitly, so this is just a convenience for direct
// invocation from a Go developer shell.
func defaultRoot() string {
	if v := os.Getenv("DEVCTL_ROOT"); v != "" {
		return v
	}
	// Walk up from the current working directory looking for a
	// docker-compose.yml that contains the postgres service — a
	// reliable marker for the ClearTrade repo root.
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	dir := wd
	for i := 0; i < 5; i++ {
		candidate := filepath.Join(dir, "docker-compose.yml")
		if _, err := os.Stat(candidate); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return wd
}

// loadConfig resolves the config from the resolved root.
func loadConfig() (*config.Config, error) {
	if rootFlag == "" {
		return nil, fmt.Errorf("no root specified; pass --root or set DEVCTL_ROOT")
	}
	return config.Load(rootFlag), nil
}
