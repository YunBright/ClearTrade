// Package orchestrator ties together the moving parts: docker compose
// for the data services, the Go backend process on the host, the
// Angular frontend, and the file watcher.
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/config"
	"github.com/YunBright/ClearTrade/tools/devctl/internal/logs"
	"github.com/YunBright/ClearTrade/tools/devctl/internal/ui"
	"github.com/fatih/color"
)

// Orchestrator is the high-level entry point used by `devctl up`.
type Orchestrator struct {
	cfg  *config.Config
	logs *logs.Store

	docker   *Docker
	backend  *Backend
	frontend *Frontend
	state    *State

	devctlLog interface {
		Close() error
	}
}

// New constructs an Orchestrator from the loaded config.
func New(cfg *config.Config) (*Orchestrator, error) {
	if err := cfg.EnsureDirs(); err != nil {
		return nil, err
	}
	store := logs.New(cfg.LogsDir)
	if err := store.EnsureAll(cfg.Services()); err != nil {
		return nil, err
	}

	state, err := LoadState(cfg.StateDir)
	if err != nil {
		return nil, err
	}

	devctlLog, err := store.OpenForWrite("devctl")
	if err != nil {
		return nil, err
	}

	o := &Orchestrator{
		cfg:      cfg,
		logs:     store,
		docker:   NewDocker(cfg.DockerBin, cfg.ComposeFile),
		backend:  NewBackend(cfg, store),
		frontend: NewFrontend(cfg, store),
		state:    state,
		devctlLog: devctlLog,
	}
	o.backend.SetDevctlLog(devctlLog)
	return o, nil
}

// Close releases the devctl log handle.
func (o *Orchestrator) Close() error {
	if o.devctlLog != nil {
		return o.devctlLog.Close()
	}
	return nil
}

// Up brings the whole stack up. It is the heart of `devctl up`:
//
//  1. Verify nothing is already listening on the target ports (and
//     if something is, complain clearly).
//  2. docker compose up -d postgres redis
//  3. wait for both to be healthy
//  4. go build the backend
//  5. start the backend
//  6. write a local proxy.conf.local.json
//  7. start the frontend
//  8. start the watcher
//
// Blocks until ctx is cancelled (SIGINT / SIGTERM).
func (o *Orchestrator) Up(ctx context.Context) error {
	o.banner()

	if err := o.checkPortsFree(); err != nil {
		return err
	}

	fmt.Fprintf(color.Error, "  %s bringing up postgres + redis (docker compose)...\n", ui.Info("→"))
	if err := o.docker.Up(ctx, "postgres", "redis"); err != nil {
		return fmt.Errorf("docker compose up: %w", err)
	}
	if err := o.docker.WaitHealthy(ctx, o.cfg.HealthTimeout, "postgres", "redis"); err != nil {
		return err
	}
	fmt.Fprintf(color.Error, "  %s postgres + redis are healthy\n", ui.Success("✓"))

	// Backend.
	fmt.Fprintf(color.Error, "  %s building backend...\n", ui.Info("→"))
	// 源比产物新?提示用户 watcher 可能漏掉了之前的改动。Build 紧接其
	// 后,会重建二进制;这条仅是让人知道"我看到你改过东西"。
	if stale, err := staleGoFiles(o.cfg.BackendDir, o.cfg.BinPath); err != nil {
		fmt.Fprintf(color.Error, "  %s stale-check failed: %v\n", ui.Warn("!"), err)
	} else if len(stale) > 0 {
		head := stale
		if len(head) > 5 {
			head = head[:5]
		}
		extra := ""
		if len(stale) > 5 {
			extra = fmt.Sprintf(" (+%d more)", len(stale)-5)
		}
		fmt.Fprintf(color.Error, "  %s source newer than %s — rebuilding (%s)%s\n",
			ui.Warn("!"), filepath.Base(o.cfg.BinPath),
			strings.Join(head, ", "), extra)
	}
	buildCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	if _, err := o.backend.Build(buildCtx); err != nil {
		cancel()
		fmt.Fprintf(color.Error, "  %s initial build failed:\n", ui.Error("✗"))
		printHeadLines(err.Error(), 12)
		return fmt.Errorf("initial build failed (see above + logs/devctl.log)")
	}
	cancel()
	if err := o.backend.Start(ctx); err != nil {
		return err
	}
	if err := o.waitPort(ctx, o.cfg.BackendPort, 30*time.Second, "backend"); err != nil {
		return err
	}
	fmt.Fprintf(color.Error, "  %s backend up: pid=%d  http://localhost:%d\n",
		ui.Success("✓"), o.backend.PID(), o.cfg.BackendPort)

	// Frontend.
	proxyPath, err := EnsureLocalProxy(o.cfg.FrontendDir)
	if err != nil {
		return err
	}
	if proxyPath != "" {
		fmt.Fprintf(color.Error, "  %s local proxy config: %s\n", ui.Dim("·"), filepath.Base(proxyPath))
	}
	if err := o.frontend.Start(ctx); err != nil {
		return err
	}
	if err := o.waitPort(ctx, o.cfg.FrontendPort, 120*time.Second, "frontend"); err != nil {
		return err
	}
	fmt.Fprintf(color.Error, "  %s frontend up: pid=%d  http://localhost:%d\n",
		ui.Success("✓"), o.frontend.PID(), o.cfg.FrontendPort)

	// Persist state.
	o.state.SetBackend(&ServiceState{PID: o.backend.PID(), Port: o.cfg.BackendPort, StartedAt: o.backend.StartedAt(), Healthy: true})
	o.state.SetFrontend(&ServiceState{PID: o.frontend.PID(), Port: o.cfg.FrontendPort, StartedAt: time.Now(), Healthy: true})
	o.state.SetPostgres(&ServiceState{Port: o.cfg.PostgresPort, StartedAt: time.Now(), Healthy: true})
	o.state.SetRedis(&ServiceState{Port: o.cfg.RedisPort, StartedAt: time.Now(), Healthy: true})
	if err := o.state.Save(); err != nil {
		fmt.Fprintf(color.Error, "  %s could not save state: %v\n", ui.Warn("!"), err)
	}

	fmt.Fprintf(color.Error, "\n  %s watching backend/ for changes — press Ctrl+C to stop.\n\n", ui.Info("◉"))

	// Block until cancelled, running the watcher.
	watchCtx, watchCancel := context.WithCancel(ctx)
	defer watchCancel()
	go func() {
		w := NewWatcher(o.cfg, func(changed []string) {
			// Concise live readout: list up to 3 changed files
			// inline; if more, summarize the remainder.
			summary := strings.Join(changed, ", ")
			if len(changed) > 3 {
				summary = strings.Join(changed[:3], ", ") + fmt.Sprintf(" (+%d more)", len(changed)-3)
			}
			fmt.Fprintf(color.Error, "  %s rebuilding (changed: %s)...\n", ui.Info("→"), summary)
			if err := o.backend.Rebuild(watchCtx); err != nil {
				// Already printed by Rebuild; nothing else to do.
				_ = err
			}
		})
		if err := w.Run(watchCtx); err != nil {
			fmt.Fprintf(color.Error, "[devctl] watcher exited: %v\n", err)
		}
	}()

	<-ctx.Done()
	fmt.Fprintf(color.Error, "\n  %s shutting down...\n", ui.Info("·"))
	return nil
}

// Down tears everything down.
func (o *Orchestrator) Down(ctx context.Context, withVolumes bool) error {
	fmt.Fprintf(color.Error, "  %s stopping backend...\n", ui.Info("→"))
	if err := o.backend.Stop(); err != nil {
		fmt.Fprintf(color.Error, "  %s %v\n", ui.Warn("!"), err)
	}
	fmt.Fprintf(color.Error, "  %s stopping frontend...\n", ui.Info("→"))
	if err := o.frontend.Stop(); err != nil {
		fmt.Fprintf(color.Error, "  %s %v\n", ui.Warn("!"), err)
	}
	// Belt-and-suspenders port mop: even if backend/frontend Stop
	// already killed something, scan the dev ports one more time so
	// any leaked listener (npm→ng grandchild, or a manually spawned
	// `ng serve` from a separate terminal) gets cleaned up. We
	// explicitly DO NOT scan 15432/16379 — those are the docker-
	// published Postgres/Redis host ports and the dev process is not
	// supposed to kill those.
	for _, port := range []int{o.cfg.BackendPort, o.cfg.FrontendPort} {
		if extras := listenersOnPort(port); len(extras) > 0 {
			fmt.Fprintf(color.Error, "  %s mopping up %d stale listener(s) on :%d (pid%s: %s)\n",
				ui.Warn("!"), len(extras), port,
				plural(len(extras)), strings.Join(joinInts(extras), ", "))
			killPidsTree(extras)
		}
	}

	if withVolumes {
		fmt.Fprintf(color.Error, "  %s docker compose down -v (dropping volumes)...\n", ui.Info("→"))
		if err := o.docker.Down(ctx, true, "postgres", "redis"); err != nil {
			fmt.Fprintf(color.Error, "  %s %v\n", ui.Warn("!"), err)
		}
	} else {
		fmt.Fprintf(color.Error, "  %s stopping postgres + redis (data preserved)...\n", ui.Info("→"))
		if err := o.docker.Stop(ctx, "postgres", "redis"); err != nil {
			fmt.Fprintf(color.Error, "  %s %v\n", ui.Warn("!"), err)
		}
	}

	o.state.Clear()
	_ = o.state.Save()
	fmt.Fprintf(color.Error, "  %s done.\n", ui.Success("✓"))
	return nil
}

// Restart rebuilds a single service.
func (o *Orchestrator) Restart(ctx context.Context, service string) error {
	switch service {
	case "backend":
		return o.backend.Rebuild(ctx)
	case "frontend":
		if err := o.frontend.Stop(); err != nil {
			return err
		}
		return o.frontend.Start(ctx)
	case "postgres", "redis":
		return o.docker.Restart(ctx, service)
	default:
		return fmt.Errorf("unknown service: %s", service)
	}
}

// Status prints the runtime status of every service.
func (o *Orchestrator) Status(ctx context.Context) error {
	fmt.Fprintf(color.Error, "\n  %-10s  %-7s  %-6s  %-21s  %s\n", "SERVICE", "PID", "PORT", "STARTED", "STATE")
	fmt.Fprintf(color.Error, "  %-10s  %-7s  %-6s  %-21s  %s\n", "-------", "---", "----", "-------", "-----")

	print := func(name string, pid, port int, started time.Time, state string) {
		pidStr := "-"
		if pid > 0 {
			pidStr = fmt.Sprintf("%d", pid)
		}
		startedStr := "-"
		if !started.IsZero() {
			startedStr = started.Format("2006-01-02 15:04:05")
		}
		marker := ui.Success("●")
		if state != "up" {
			marker = ui.Dim("○")
		}
		fmt.Fprintf(color.Error, "  %-10s  %-7s  %-6d  %-21s  %s %s\n", name, pidStr, port, startedStr, marker, state)
	}

	// backend/frontend from our in-memory view.
	bPID := o.backend.PID()
	bStarted := o.backend.StartedAt()
	if bPID > 0 && o.backend.IsRunning() {
		print("backend", bPID, o.cfg.BackendPort, bStarted, "up")
	} else {
		print("backend", 0, o.cfg.BackendPort, time.Time{}, "stopped")
	}

	fPID := o.frontend.PID()
	if fPID > 0 && o.frontend.IsRunning() {
		print("frontend", fPID, o.cfg.FrontendPort, time.Now(), "up")
	} else {
		print("frontend", 0, o.cfg.FrontendPort, time.Time{}, "stopped")
	}

	// postgres/redis from docker.
	stat, err := o.docker.Status(ctx, "postgres", "redis")
	if err == nil {
		for _, svc := range []string{"postgres", "redis"} {
			s := stat[svc]
			port := o.cfg.PostgresPort
			if svc == "redis" {
				port = o.cfg.RedisPort
			}
			state := "stopped"
			if s.Running {
				state = "up"
				if s.Health != "" {
					state = state + "/" + s.Health
				}
			}
			print(svc, 0, port, time.Time{}, state)
		}
	}
	fmt.Fprintln(color.Error)
	return nil
}

// Doctor is a pre-flight check used by `devctl doctor`.
type DoctorCheck struct {
	Name    string
	OK      bool
	Message string
}

// Doctor runs all the pre-flight checks. It is best-effort: every
// individual check is recorded, not aggregated into a single error.
func (o *Orchestrator) Doctor(ctx context.Context) ([]DoctorCheck, error) {
	checks := []DoctorCheck{
		o.checkDocker(ctx),
		o.checkGo(),
		o.checkNode(),
		o.checkEnvFile(),
		o.checkPort(o.cfg.BackendPort, "backend"),
		o.checkPort(o.cfg.FrontendPort, "frontend"),
		o.checkPort(o.cfg.PostgresPort, "postgres (host port)"),
		o.checkPort(o.cfg.RedisPort, "redis (host port)"),
	}
	return checks, nil
}

// ----- helpers -----

func (o *Orchestrator) banner() {
	ui.Banner(o.cfg.FrontendPort, o.cfg.BackendPort, o.cfg.PostgresPort, o.cfg.RedisPort)
}

func (o *Orchestrator) checkPortsFree() error {
	for _, p := range []struct {
		port    int
		service string
	}{
		{o.cfg.BackendPort, "backend"},
		{o.cfg.FrontendPort, "frontend"},
	} {
		if isPortBusy(p.port) {
			// One more probe using PowerShell / lsof to get the real
			// listeners' PIDs (covers IPv6 ::1 leaks that net.Listen
			// can't see). If we find any, mop them up before failing —
			// the dev experience should be "just press up again",
			// not "find the PID manually first".
			extras := listenersOnPort(p.port)
			if len(extras) > 0 {
				fmt.Fprintf(color.Error, "  %s port %d (%s) is busy; killing %d stale listener(s) (pid%s: %s) and retrying...\n",
					ui.Info("·"), p.port, p.service, len(extras),
					plural(len(extras)), strings.Join(joinInts(extras), ", "))
				killPidsTree(extras)
				// Give the OS a moment to release the socket.
				time.Sleep(500 * time.Millisecond)
				if !isPortBusy(p.port) {
					continue
				}
			}
			return fmt.Errorf(
				"port %d (%s) is still in use after the mop-up attempt.\n"+
					"  · 看看是不是有别的程序占着:\n"+
					"      Get-NetTCPConnection -LocalPort %d -State Listen | Select OwningProcess\n"+
					"  · 或者彻底重起 devctl:\n"+
					"      pwsh -File scripts\\devctl.ps1 down",
				p.port, p.service, p.port)
		}
	}
	return nil
}

func isPortBusy(port int) bool {
	// 双栈检查:IPv4 + IPv6 任一被占即视为忙。
	// 单纯 net.Listen("tcp", "127.0.0.1:PORT") 只检 IPv4,会漏掉
	// 旧 ng serve / 其他工具 listen 在 IPv6 ::1 的情形。
	for _, addr := range []string{
		fmt.Sprintf("127.0.0.1:%d", port),
		fmt.Sprintf("[::1]:%d", port),
	} {
		l, err := net.Listen("tcp", addr)
		if err != nil {
			return true
		}
		_ = l.Close()
	}
	return false
}

func (o *Orchestrator) waitPort(ctx context.Context, port int, timeout time.Duration, name string) error {
	deadline := time.Now().Add(timeout)
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	// 跟 isPortBusy 一样走双栈:有些服务(比如 ng serve 在 Windows 上)
	// 经常只 listen 在 [::1],纯 IPv4 拨号会卡满整个 timeout。
	addrs := []string{
		fmt.Sprintf("127.0.0.1:%d", port),
		fmt.Sprintf("[::1]:%d", port),
	}
	for {
		for _, addr := range addrs {
			conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
			if err == nil {
				_ = conn.Close()
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for %s on :%d (see logs/%s.log)", name, port, name)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

// staleGoFiles returns the .go files under backendDir whose mtime is
// newer than the existing binary at binPath. Used by Up() to surface
// a heads-up when the binary looks stale — typically because the
// file watcher missed an earlier edit. Returns (nil, nil) when the
// binary doesn't exist (first build) or no source is newer.
func staleGoFiles(backendDir, binPath string) ([]string, error) {
	binInfo, err := os.Stat(binPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var stale []string
	walkErr := filepath.WalkDir(backendDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			// 跳过产物/依赖目录,跟 watcher.addRecursive 保持一致。
			name := d.Name()
			if name == "bin" || name == "node_modules" || name == ".git" || name == "dist" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.ModTime().After(binInfo.ModTime()) {
			if rel, err := filepath.Rel(backendDir, path); err == nil {
				stale = append(stale, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	sort.Strings(stale)
	return stale, nil
}

func (o *Orchestrator) checkDocker(ctx context.Context) DoctorCheck {
	c := execCheck(ctx, o.cfg.DockerBin, "version", "--format", "{{.Server.Version}}")
	return DoctorCheck{
		Name:    "docker daemon",
		OK:      c.ok,
		Message: c.message,
	}
}

func (o *Orchestrator) checkGo() DoctorCheck {
	c := execCheck(nil, o.cfg.GoBin, "version")
	msg := trim(c.message)
	ok := c.ok
	var got *goVersion
	if ok {
		got = parseGoVersion(msg)
		if got == nil {
			ok = false
		}
	}
	const wantMajor, wantMinor = 1, 23
	satisfied := ok && (got.major > wantMajor || (got.major == wantMajor && got.minor >= wantMinor))
	return DoctorCheck{
		Name:    fmt.Sprintf("go ≥ %d.%d", wantMajor, wantMinor),
		OK:      satisfied,
		Message: msg,
	}
}

func (o *Orchestrator) checkNode() DoctorCheck {
	c := execCheck(nil, o.cfg.NpmBin, "--version")
	return DoctorCheck{
		Name:    "npm (Node) installed",
		OK:      c.ok,
		Message: trim(c.message),
	}
}

func (o *Orchestrator) checkEnvFile() DoctorCheck {
	if _, err := os.Stat(o.cfg.EnvFile); err != nil {
		return DoctorCheck{
			Name:    ".env exists",
			OK:      false,
			Message: fmt.Sprintf("%s not found (copy .env.example to .env)", o.cfg.EnvFile),
		}
	}
	return DoctorCheck{
		Name:    ".env exists",
		OK:      true,
		Message: o.cfg.EnvFile,
	}
}

func (o *Orchestrator) checkPort(port int, name string) DoctorCheck {
	busy := isPortBusy(port)
	return DoctorCheck{
		Name:    fmt.Sprintf("port %d free (%s)", port, name),
		OK:      !busy,
		Message: ifElse(busy, "in use", "free"),
	}
}

type checkResult struct {
	ok      bool
	message string
}

// goVersion is a minimal major.minor.patch triple extracted from
// `go version`'s output (e.g. "go version go1.26.3 windows/amd64"
// → {1, 26, 3}). Only the parts we compare against are populated.
type goVersion struct {
	major, minor, patch int
}

// parseGoVersion pulls the X.Y.Z out of any `go version`-shaped
// string. Returns nil if no version is found.
func parseGoVersion(s string) *goVersion {
	// Look for the first occurrence of "go<digits>.<digits>...".
	for i := 0; i < len(s); i++ {
		if i+2 >= len(s) || s[i] != 'g' || s[i+1] != 'o' {
			continue
		}
		if s[i+2] < '0' || s[i+2] > '9' {
			continue
		}
		rest := s[i+2:]
		var v goVersion
		n, _ := fmt.Sscanf(rest, "%d.%d.%d", &v.major, &v.minor, &v.patch)
		if n >= 2 {
			return &v
		}
	}
	return nil
}

func execCheck(ctx context.Context, name string, args ...string) checkResult {
	var c *exec.Cmd
	if ctx != nil {
		c = exec.CommandContext(ctx, name, args...)
	} else {
		c = exec.Command(name, args...)
	}
	out, err := c.CombinedOutput()
	msg := trim(string(out))
	if err != nil {
		if msg == "" {
			msg = err.Error()
		}
		return checkResult{ok: false, message: msg}
	}
	return checkResult{ok: true, message: msg}
}

func trim(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == ' ' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

func ifElse(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

// ----- signal handling -----

// WithSignals returns a context that is cancelled on SIGINT / SIGTERM
// (or Ctrl+C / Ctrl+Break on Windows).
func WithSignals(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-sigCh:
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx, cancel
}

// errTimeout is a sentinel for "I gave up". Currently unused but kept
// to make error type assertions explicit at call sites.
var errTimeout = errors.New("timeout")
