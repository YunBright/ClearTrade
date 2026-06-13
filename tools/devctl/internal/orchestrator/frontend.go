package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/config"
	"github.com/YunBright/ClearTrade/tools/devctl/internal/logs"
	"github.com/YunBright/ClearTrade/tools/devctl/internal/ui"
	"github.com/fatih/color"
)

// Frontend supervises `npm start` (which itself runs `ng serve`). We
// don't replicate Angular's own file watcher — the dev server does
// HMR / auto-rebuild natively.
type Frontend struct {
	cfg  *config.Config
	logs *logs.Store

	mu      sync.Mutex
	cmd     *exec.Cmd
	started time.Time
}

// NewFrontend constructs a Frontend supervisor.
func NewFrontend(cfg *config.Config, store *logs.Store) *Frontend {
	return &Frontend{cfg: cfg, logs: store}
}

// PID returns the running frontend PID, or 0 if not running.
func (f *Frontend) PID() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cmd == nil || f.cmd.Process == nil {
		return 0
	}
	return f.cmd.Process.Pid
}

// IsRunning reports whether the supervised process is still alive.
func (f *Frontend) IsRunning() bool {
	f.mu.Lock()
	c := f.cmd
	f.mu.Unlock()
	if c == nil || c.Process == nil {
		return false
	}
	return c.ProcessState == nil
}

// Start spawns `npm start` in the frontend directory. If a local
// proxy.conf.local.json has been generated, it's passed via
// --proxy-config so Angular's dev server proxies /api to our host
// backend.
func (f *Frontend) Start(ctx context.Context) error {
	f.mu.Lock()
	if f.cmd != nil && f.cmd.Process != nil && f.cmd.ProcessState == nil {
		f.mu.Unlock()
		return errors.New("frontend already running")
	}
	f.mu.Unlock()

	proxyArgs, err := proxyArgs(f.cfg.FrontendDir)
	if err != nil {
		return err
	}

	logFile, err := f.logs.OpenForWrite("frontend")
	if err != nil {
		return err
	}

	args := []string{"start"}
	args = append(args, proxyArgs...)

	cmd := exec.CommandContext(ctx, f.cfg.NpmBin, args...)
	cmd.Dir = f.cfg.FrontendDir
	cmd.Stdout = logFile
	cmd.Stderr = logFile

	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return err
	}

	f.mu.Lock()
	f.cmd = cmd
	f.started = time.Now()
	f.mu.Unlock()

	// The frontend takes a while to compile and bind to :4200 — the
	// caller (orchestrator.Up) polls the port separately.

	go func() {
		_ = cmd.Wait()
		_ = logFile.Close()
		f.mu.Lock()
		if f.cmd == cmd {
			f.cmd = nil
		}
		f.mu.Unlock()
	}()
	return nil
}

// Stop kills the running frontend (if any). As a fallback, also
// mops up any process currently LISTENing on the frontend port —
// critical because npm start spawns ng serve as a grandchild whose
// PID is not tracked here, and users often also start `ng serve`
// manually in another terminal before devctl can track it.
func (f *Frontend) Stop() error {
	f.mu.Lock()
	cmd := f.cmd
	f.cmd = nil
	f.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		// On Windows, npm start spawns ng serve as a grandchild; Kill
		// on the npm PID may not propagate. Best effort.
		_ = cmd.Process.Kill()
		done := make(chan struct{})
		go func() {
			_, _ = cmd.Process.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		// Also try to clean up any ng-serve grandchild on Windows.
		killPidsTree([]int{cmd.Process.Pid})
	}
	// Mop-up: anything still LISTENing on the frontend port (typical
	// case: a manually-spawned `ng serve` or a leaked node.exe from
	// a previous devctl run), kill it too.
	if extras := listenersOnPort(f.cfg.FrontendPort); len(extras) > 0 {
		fmt.Fprintf(color.Error, "  %s mopping up %d stale listener(s) on :%d (pid%s: %s)\n",
			ui.Warn("!"), len(extras), f.cfg.FrontendPort,
			plural(len(extras)), strings.Join(joinInts(extras), ", "))
		killPidsTree(extras)
	}
	return nil
}

// proxyArgs returns the --proxy-config flag value if a local proxy
// file exists, otherwise nil. npm forwards extra args to `ng` via
// `--`.
func proxyArgs(frontendDir string) ([]string, error) {
	local := frontendDir + "/proxy.conf.local.json"
	if _, err := os.Stat(local); err == nil {
		return []string{"--", "--proxy-config", "proxy.conf.local.json"}, nil
	}
	return nil, nil
}

// Print a single confirmation line — used by orchestrator.Up.
func (f *Frontend) PrintSummary() {
	pid := f.PID()
	if pid == 0 {
		fmt.Fprintf(color.Error, "  %s frontend NOT running\n", ui.Warn("!"))
		return
	}
	fmt.Fprintf(color.Error, "  %s frontend up: pid=%d  http://localhost:%d\n",
		ui.Success("✓"), pid, f.cfg.FrontendPort)
}
