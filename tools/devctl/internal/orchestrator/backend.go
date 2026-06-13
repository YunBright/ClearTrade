package orchestrator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/config"
	"github.com/YunBright/ClearTrade/tools/devctl/internal/logs"
	"github.com/YunBright/ClearTrade/tools/devctl/internal/ui"
	"github.com/fatih/color"
	"github.com/joho/godotenv"
)

// Backend supervises the Go backend process. It can Build (go build),
// Start (exec the binary), Stop (kill the running PID), and Rebuild
// (kill+build+start).
type Backend struct {
	cfg  *config.Config
	logs *logs.Store

	mu      sync.Mutex
	cmd     *exec.Cmd
	started time.Time

	// devctl.log writer — kept open for the lifetime of the
	// orchestrator.
	devctlLog io.WriteCloser
}

// NewBackend constructs a Backend supervisor.
func NewBackend(cfg *config.Config, store *logs.Store) *Backend {
	return &Backend{cfg: cfg, logs: store}
}

// SetDevctlLog wires the devctl.log writer. Every rebuild/cycle event
// the orchestrator emits goes here.
func (b *Backend) SetDevctlLog(w io.WriteCloser) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.devctlLog = w
}

func (b *Backend) devctlLogf(format string, args ...any) {
	if b.devctlLog == nil {
		return
	}
	line := fmt.Sprintf("[%s] [devctl] %s\n", time.Now().Format("2006-01-02T15:04:05-07:00"), fmt.Sprintf(format, args...))
	_, _ = io.WriteString(b.devctlLog, line)
}

// PID returns the running backend PID, or 0 if not running.
func (b *Backend) PID() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cmd == nil || b.cmd.Process == nil {
		return 0
	}
	return b.cmd.Process.Pid
}

// StartedAt returns when the current backend process started.
func (b *Backend) StartedAt() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.started
}

// IsRunning checks whether the supervised process is still alive. We
// use Signal(0) which works on Windows for our purposes.
func (b *Backend) IsRunning() bool {
	b.mu.Lock()
	c := b.cmd
	b.mu.Unlock()
	if c == nil || c.Process == nil {
		return false
	}
	// On Windows, Process.Signal isn't always supported, so we use
	// the simpler approach: if Wait() would return immediately it's
	// already done. exec.Cmd exposes ProcessState.
	return c.ProcessState == nil
}

// Build runs `go build` to produce the backend binary AND atomically
// swaps it into place via os.Rename. Used by the initial-build path
// in orchestrator.Up where no previous backend process is holding
// BinPath. Returns the build duration so callers can report it.
//
// For the hot-reload path, callers should use buildToTmp + promoteTmp
// directly so they can Stop() the running backend between the two
// steps — see Rebuild().
func (b *Backend) Build(ctx context.Context) (time.Duration, error) {
	tmpBin, elapsed, err := b.buildToTmp(ctx)
	if err != nil {
		return elapsed, err
	}
	if err := b.promoteTmp(tmpBin); err != nil {
		return elapsed, err
	}
	return elapsed, nil
}

// buildToTmp compiles the backend into BinPath+".new" WITHOUT renaming.
// Build output (stdout+stderr of `go build`) is streamed live: to the
// terminal with a dim "[build]" prefix so the user sees progress in
// real time, to devctl.log for after-the-fact debugging, and to a
// bounded in-memory buffer so on failure the captured text can be
// returned as the error string (printHeadLines uses it).
//
// The rename-into-place is deliberately NOT done here because on
// Windows the previously-running api.exe holds an OS-level handle on
// BinPath; renaming over it fails with ERROR_SHARING_VIOLATION. The
// caller is expected to Stop() the running process before calling
// promoteTmp.
func (b *Backend) buildToTmp(ctx context.Context) (tmpBin string, elapsed time.Duration, err error) {
	binDir := filepath.Dir(b.cfg.BinPath)
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", 0, err
	}
	tmpBin = b.cfg.BinPath + ".new"

	// Build a writer that fans the compiler's output into three sinks:
	// - terminal (with [build] prefix) so the user sees progress
	// - devctl.log so a session record is preserved
	// - bounded in-memory buffer so on failure we can re-emit the head
	//   of the error text via printHeadLines (cmd.Run() by itself only
	//   returns "exit status 1", losing the compiler diagnostics).
	var captured bytes.Buffer
	capLimited := &boundedWriter{w: &captured, max: 64 * 1024}
	termWriter := newLinePrefixer(color.Error, ui.Dim("[build]")+" ")

	sinks := []io.Writer{termWriter, capLimited}
	if b.devctlLog != nil {
		sinks = append(sinks, b.devctlLog)
	}
	out := io.MultiWriter(sinks...)

	start := time.Now()
	cmd := exec.CommandContext(ctx, b.cfg.GoBin, "build", "-o", tmpBin, "./cmd/api")
	cmd.Dir = b.cfg.BackendDir
	cmd.Stdout = out
	cmd.Stderr = out
	runErr := cmd.Run()
	elapsed = time.Since(start)

	if runErr != nil {
		b.devctlLogf("build FAILED in %s: %v", elapsed.Round(time.Millisecond), runErr)
		msg := captured.String()
		if msg == "" {
			msg = runErr.Error()
		}
		return tmpBin, elapsed, fmt.Errorf("%s", msg)
	}
	return tmpBin, elapsed, nil
}

// promoteTmp atomically renames tmpBin to BinPath. The caller must
// ensure BinPath is not held by any process (on Windows a locked
// file cannot be rename-replaced — os.Rename returns a sharing
// violation otherwise).
func (b *Backend) promoteTmp(tmpBin string) error {
	return os.Rename(tmpBin, b.cfg.BinPath)
}

// Start execs the backend binary. It captures stdout+stderr into the
// backend log file. The call is non-blocking; the goroutine continues
// to forward output until the process exits.
func (b *Backend) Start(ctx context.Context) error {
	b.mu.Lock()
	if b.cmd != nil && b.cmd.Process != nil && b.cmd.ProcessState == nil {
		b.mu.Unlock()
		return errors.New("backend already running")
	}
	b.mu.Unlock()

	// Load .env so the child sees all CT_* / DB_HOST / REDIS_HOST
	// variables. We pass them in via cmd.Env.
	envMap, err := godotenv.Read(b.cfg.EnvFile)
	if err != nil {
		return fmt.Errorf("load .env: %w (run `devctl doctor`)", err)
	}
	env := make([]string, 0, len(envMap))
	for k, v := range envMap {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	// Ensure DB_HOST / DB_PORT / REDIS_HOST / REDIS_PORT point at
	// the docker-published host ports (since the backend is now
	// running outside the compose network — it can't reach the
	// service hostnames like `postgres` / `redis`).
	env = overrideEnv(env, "DB_HOST", "127.0.0.1")
	env = overrideEnv(env, "DB_PORT", fmt.Sprintf("%d", b.cfg.PostgresPort))
	env = overrideEnv(env, "REDIS_HOST", "127.0.0.1")
	env = overrideEnv(env, "REDIS_PORT", fmt.Sprintf("%d", b.cfg.RedisPort))

	logFile, err := b.logs.OpenForWrite("backend")
	if err != nil {
		return err
	}

	// Tee the backend's stdout/stderr into BOTH the terminal (so the
	// operator sees gin's access logs in real time alongside devctl's
	// own status messages) AND the per-service log file (so
	// `devctl logs backend -f` and post-mortem inspection still work).
	// Only the terminal sink gets a "[backend] " prefix — the log file
	// stays a verbatim copy of the process output so logs/backend.log
	// is byte-for-byte identical to the previous behaviour.
	termPrefix := ui.Dim("[backend]") + " "
	tee := io.MultiWriter(newLinePrefixer(color.Error, termPrefix), logFile)

	cmd := exec.CommandContext(ctx, b.cfg.BinPath)
	cmd.Dir = b.cfg.BackendDir
	cmd.Env = env
	cmd.Stdout = tee
	cmd.Stderr = tee

	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return err
	}

	b.mu.Lock()
	b.cmd = cmd
	b.started = time.Now()
	b.mu.Unlock()

	b.devctlLogf("backend started: pid=%d port=%d", cmd.Process.Pid, b.cfg.BackendPort)

	// Wait in a goroutine so the caller can return immediately. When
	// the process exits we record its state.
	go func() {
		_ = cmd.Wait()
		_ = logFile.Close()
		b.mu.Lock()
		if b.cmd == cmd {
			b.cmd = nil
		}
		b.mu.Unlock()
		if cmd.ProcessState != nil {
			b.devctlLogf("backend exited: code=%d", cmd.ProcessState.ExitCode())
		}
	}()
	return nil
}

// Stop kills the running backend (if any). Safe to call multiple
// times. As a fallback, also mops up any process currently LISTENing
// on the backend port — covers cases where the user previously killed
// devctl or started a backend manually and `b.cmd` is nil.
func (b *Backend) Stop() error {
	b.mu.Lock()
	cmd := b.cmd
	b.cmd = nil
	b.mu.Unlock()
	killedTracked := false
	if cmd != nil && cmd.Process != nil {
		// On Windows, .Kill is forceful — there's no SIGTERM
		// equivalent. The backend is designed to handle this.
		if err := cmd.Process.Kill(); err != nil {
			fmt.Fprintf(color.Error, "  %s kill tracked backend pid=%d: %v\n",
				ui.Warn("!"), cmd.Process.Pid, err)
		} else {
			killedTracked = true
		}
		done := make(chan struct{})
		go func() {
			_, _ = cmd.Process.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		if killedTracked {
			b.devctlLogf("backend stopped (tracked pid=%d)", cmd.Process.Pid)
		}
	}
	// Mop-up: anything still LISTENing on the backend port, kill it
	// too. This handles stale api.exe processes that devctl didn't
	// spawn.
	if extras := listenersOnPort(b.cfg.BackendPort); len(extras) > 0 {
		fmt.Fprintf(color.Error, "  %s mopping up %d stale listener(s) on :%d (pid%s: %s)\n",
			ui.Warn("!"), len(extras), b.cfg.BackendPort,
			plural(len(extras)), strings.Join(joinInts(extras), ", "))
		killPidsTree(extras)
	}
	return nil
}

// Rebuild compiles the backend to a temp file, then (only on build
// success) stops the old process, renames the new binary into place,
// and starts it. Emits a compact "✓ rebuilt in 1.2s (pid=12345)" or
// "✗ build failed:\n  <first 8 lines>" to stderr so the user gets
// immediate live feedback. The streaming compiler output (via
// buildToTmp) also reaches the terminal in real time.
//
// Contract preserved: if the build fails, the previously-running
// backend keeps serving — exactly what DEV.md promises. The reorder
// vs. the old "Build (with rename) then Stop then Start" matters on
// Windows: the running api.exe holds BinPath open, so a rename-over
// fails with ERROR_SHARING_VIOLATION. Splitting buildToTmp /
// promoteTmp lets us Stop between the compile and the rename.
func (b *Backend) Rebuild(ctx context.Context) error {
	// Per-build timeout. The initial-build path in orchestrator.Up has
	// the same 3-minute guard; without one here a stuck compile would
	// wedge the watcher loop indefinitely (the watchCtx only cancels
	// on Ctrl+C).
	buildCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()

	// Step 1: compile to a temp file WITHOUT renaming. Old backend
	// keeps running.
	tmpBin, elapsed, err := b.buildToTmp(buildCtx)
	if err != nil {
		fmt.Fprintf(color.Error, "  %s build failed in %s:\n", ui.Error("✗"), elapsed.Round(time.Millisecond))
		// Compiler output already streamed live via [build]; the head
		// lines here are a recap so the user doesn't have to scroll
		// back up to see what broke.
		printHeadLines(err.Error(), 8)
		return err
	}

	// Step 2: build succeeded → stop the old process so it releases
	// BinPath, rename the temp file into place, start the new one.
	if err := b.Stop(); err != nil {
		fmt.Fprintf(color.Error, "  %s stop old backend: %v\n", ui.Warn("!"), err)
	}
	if err := b.promoteTmp(tmpBin); err != nil {
		fmt.Fprintf(color.Error, "  %s promote new binary: %v\n", ui.Error("✗"), err)
		return err
	}
	if err := b.Start(ctx); err != nil {
		fmt.Fprintf(color.Error, "  %s restart failed: %v\n", ui.Error("✗"), err)
		return err
	}
	fmt.Fprintf(color.Error, "  %s rebuilt in %s (pid=%d)\n",
		ui.Success("✓"), elapsed.Round(time.Millisecond), b.PID())
	return nil
}

// printHeadLines writes the first n lines of s to stderr, each
// indented for readability. If s has more lines, prints a "(+N more
// lines, see logs/devctl.log)" footer.
func printHeadLines(s string, n int) {
	lines := splitLines(s)
	limit := n
	if limit > len(lines) {
		limit = len(lines)
	}
	for i := 0; i < limit; i++ {
		fmt.Fprintf(color.Error, "      %s\n", lines[i])
	}
	if len(lines) > n {
		fmt.Fprintf(color.Error, "      %s (+%d more lines, see logs/devctl.log)\n",
			ui.Dim("…"), len(lines)-n)
	}
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			// trim trailing \r on Windows
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			if line != "" {
				out = append(out, line)
			}
			start = i + 1
		}
	}
	if start < len(s) {
		tail := s[start:]
		if tail != "" {
			out = append(out, tail)
		}
	}
	return out
}

// overrideEnv replaces a key in env. If absent, the key is appended.
func overrideEnv(env []string, key, value string) []string {
	prefix := key + "="
	for i, kv := range env {
		if len(kv) > len(prefix) && kv[:len(prefix)] == prefix {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

// linePrefixer wraps an io.Writer and prepends a fixed prefix to the
// start of every line it sees. It is byte-oriented (no internal line
// buffer): each Write either starts inside a line (no prefix needed)
// or at a line boundary (prefix written first). Used to tag the
// backend process's stdout/stderr with "[backend] " so its output is
// visually distinct from devctl's own status lines when both share
// the same terminal.
//
// Not safe for concurrent use; only one goroutine should write at a
// time. In our case the wrapped writer is fed exclusively by
// exec.Cmd.Stdout/Stderr (a single OS pipe reader goroutine), so
// that's fine.
type linePrefixer struct {
	w          io.Writer
	prefix     []byte
	atLineHead bool
}

func newLinePrefixer(w io.Writer, prefix string) *linePrefixer {
	return &linePrefixer{w: w, prefix: []byte(prefix), atLineHead: true}
}

func (l *linePrefixer) Write(p []byte) (int, error) {
	total := len(p)
	for len(p) > 0 {
		if l.atLineHead {
			if _, err := l.w.Write(l.prefix); err != nil {
				return total - len(p), err
			}
			l.atLineHead = false
		}
		// Write up to and including the next '\n', or all remaining
		// bytes if there is no newline in this chunk.
		idx := bytes.IndexByte(p, '\n')
		var chunk []byte
		if idx < 0 {
			chunk = p
		} else {
			chunk = p[:idx+1]
		}
		n, err := l.w.Write(chunk)
		if err != nil {
			return total - len(p) + n, err
		}
		if idx >= 0 {
			l.atLineHead = true
		}
		p = p[len(chunk):]
	}
	return total, nil
}

// boundedWriter forwards at most `max` bytes to the underlying writer
// and silently discards anything beyond that, while still claiming
// every input byte was written (so upstream io.MultiWriter doesn't
// see io.ErrShortWrite). Used to cap the in-memory capture of `go
// build` output for printHeadLines without risking unbounded growth
// if the compiler decides to emit a megabyte of errors.
type boundedWriter struct {
	w   io.Writer
	max int
	n   int
}

func (b *boundedWriter) Write(p []byte) (int, error) {
	if b.n >= b.max {
		return len(p), nil
	}
	room := b.max - b.n
	if room > len(p) {
		room = len(p)
	}
	written, err := b.w.Write(p[:room])
	b.n += written
	if err != nil {
		return written, err
	}
	return len(p), nil
}
