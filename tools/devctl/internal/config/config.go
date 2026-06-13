// Package config holds the runtime configuration for devctl.
//
// Defaults match the project layout: Postgres + Redis in Docker (via the
// existing docker-compose.yml), backend run natively on the host, frontend
// served by `ng serve`. A devctl.yaml in the project root can override any
// of these — but everything sensible works out of the box.
package config

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Config is the resolved configuration used by every subcommand.
type Config struct {
	// Root is the ClearTrade repository root. All relative paths are
	// resolved against this directory.
	Root string

	// BackendDir, FrontendDir are absolute paths to backend/ and
	// frontend/tradewind/ respectively.
	BackendDir  string
	FrontendDir string

	// BinPath is where the backend binary is built.
	BinPath string

	// LogsDir is where per-service log files are written.
	LogsDir string

	// StateDir holds devctl's own bookkeeping (PIDs, etc.).
	StateDir string

	// EnvFile is the path to .env that is loaded and passed to the
	// backend process. Typically <root>/.env.
	EnvFile string

	// ComposeFile is the docker-compose.yml we delegate to for the
	// data services.
	ComposeFile string

	// BackendPort, FrontendPort are the listening ports for each.
	BackendPort  int
	FrontendPort int

	// PostgresPort, RedisPort are the *host* ports the data services
	// are published on (matches docker-compose.yml).
	PostgresPort int
	RedisPort    int

	// Debounce is how long we wait for the file activity to settle
	// before kicking off a backend rebuild.
	Debounce time.Duration

	// HealthTimeout is how long we wait for Postgres/Redis to be
	// healthy after `docker compose up`.
	HealthTimeout time.Duration

	// DockerBin, ComposeBin let the user override the docker / docker
	// compose executables (useful when running inside a sandbox).
	DockerBin   string
	ComposeBin  string
	NpmBin      string
	GoBin       string
}

// Load resolves the configuration. It looks at the optional devctl.yaml,
// falls back to defaults, and then resolves everything against root.
func Load(root string) *Config {
	cfg := &Config{
		Root:          root,
		BackendDir:    filepath.Join(root, "backend"),
		FrontendDir:   filepath.Join(root, "frontend", "tradewind"),
		BinPath:       filepath.Join(root, "backend", "bin", "api.exe"),
		LogsDir:       filepath.Join(root, "logs"),
		StateDir:      filepath.Join(root, ".devctl"),
		EnvFile:       filepath.Join(root, ".env"),
		ComposeFile:   filepath.Join(root, "docker-compose.yml"),
		BackendPort:   8080,
		FrontendPort:  4200,
		PostgresPort:  15432,
		RedisPort:     16379,
		Debounce:      500 * time.Millisecond,
		HealthTimeout: 60 * time.Second,
		DockerBin:     "docker",
		ComposeBin:    "docker", // we always call `docker compose ...`
		NpmBin:        "npm",
		GoBin:         "go",
	}

	// Honour the CT_* env overrides so the same binaries can be run
	// from anywhere (CI, PowerShell wrapper, etc.).
	if v := os.Getenv("DEVCTL_ROOT"); v != "" {
		cfg.Root = v
		cfg.BackendDir = filepath.Join(v, "backend")
		cfg.FrontendDir = filepath.Join(v, "frontend", "tradewind")
		cfg.BinPath = filepath.Join(v, "backend", "bin", "api.exe")
		cfg.LogsDir = filepath.Join(v, "logs")
		cfg.StateDir = filepath.Join(v, ".devctl")
		cfg.EnvFile = filepath.Join(v, ".env")
		cfg.ComposeFile = filepath.Join(v, "docker-compose.yml")
	}
	if v := os.Getenv("DEVCTL_BACKEND_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.BackendPort = n
		}
	}
	if v := os.Getenv("DEVCTL_FRONTEND_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.FrontendPort = n
		}
	}

	// On non-Windows hosts the binary is `api`, not `api.exe`.
	if goos := os.Getenv("GOOS"); goos != "windows" {
		cfg.BinPath = filepath.Join(cfg.Root, "backend", "bin", "api")
	}

	return cfg
}

// EnsureDirs makes sure the runtime directories exist.
func (c *Config) EnsureDirs() error {
	for _, d := range []string{c.LogsDir, c.StateDir, filepath.Dir(c.BinPath)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// Services returns the canonical service names. Used by `logs` and
// `restart` to validate input.
func (c *Config) Services() []string {
	return []string{"backend", "frontend", "postgres", "redis"}
}
