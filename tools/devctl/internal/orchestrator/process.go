package orchestrator

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// isWindows reports whether we're on a Windows host. Used to choose
// between taskkill (Windows) and pkill/kill (Unix).
func isWindows() bool {
	return os.PathSeparator == '\\' && os.PathListSeparator == ';'
}

// listenersOnPort returns the OS-level PIDs of every process currently
// in LISTEN state on the given TCP port.
//
// Why PowerShell on Windows: the legacy `netstat` exe is no longer on
// PATH in many Windows 11 PowerShell sessions (System32 isn't in the
// implicit PATH), and a missing command silently returns no output —
// which is the bug that caused port 4200/8080 to be reported clean
// while still occupied. PowerShell ships with every Windows install
// and `Get-NetTCPConnection` always works.
//
// IMPORTANT: we don't just call `exec.Command("powershell", ...)`
// because bare `powershell` may not be on PATH in some sessions. We
// probe a list of canonical paths and fall back to PATH lookup.
//
// On Unix, fall back to `lsof` (preferred) or `ss`.
func listenersOnPort(port int) []int {
	portStr := strconv.Itoa(port)
	seen := map[int]bool{}
	var out []int
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		pid, err := strconv.Atoi(s)
		if err != nil || pid <= 0 || seen[pid] {
			return
		}
		seen[pid] = true
		out = append(out, pid)
	}

	if isWindows() {
		script := fmt.Sprintf(
			`Get-NetTCPConnection -LocalPort %s -State Listen -ErrorAction SilentlyContinue `+
				`| Select-Object -ExpandProperty OwningProcess`,
			portStr)
		for _, exe := range powershellCandidates() {
			ps := exec.Command(exe, "-NoProfile", "-NonInteractive", "-Command", script)
			raw, err := ps.Output()
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(raw), "\n") {
				add(line)
			}
			if len(out) > 0 || len(raw) > 0 {
				return out
			}
		}
		return out
	}

	// Unix: try lsof, then ss.
	for _, args := range [][]string{
		{"lsof", "-iTCP:" + portStr, "-sTCP:LISTEN", "-t"},
		{"ss", "-tlnpH", "sport = :" + portStr},
	} {
		raw, err := exec.Command(args[0], args[1:]...).Output()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			// ss prints "users:((\"ng\",pid=12345,...))" — extract pid
			if i := strings.Index(line, "pid="); i >= 0 {
				rest := line[i+4:]
				end := 0
				for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
					end++
				}
				add(rest[:end])
				continue
			}
			add(line)
		}
		if len(out) > 0 {
			return out
		}
	}
	return out
}

// powershellCandidates returns the list of executable paths to try
// when invoking PowerShell on Windows. The first one that exists on
// disk wins. We need this because some Windows PowerShell sessions
// (e.g. ones run from the Run dialog or a non-elevated shortcut)
// don't have `C:\Windows\System32` on PATH, so a bare `powershell`
// invocation from Go's exec fails silently.
func powershellCandidates() []string {
	env := os.Getenv("SystemRoot")
	if env == "" {
		env = `C:\Windows`
	}
	psHome := os.Getenv("PSHOME")
	system32 := env + `\System32`
	return []string{
		psHome + `\powershell.exe`, // typical for Windows PS 5.1
		system32 + `\WindowsPowerShell\v1.0\powershell.exe`,
		env + `\Sysnative\WindowsPowerShell\v1.0\powershell.exe`, // 32-bit PS on 64-bit OS
		system32 + `\wbem\powershell.exe`,                       // legacy / some containers
		`C:\Program Files\PowerShell\7\pwsh.exe`,               // PS 7+
		`powershell.exe`, // PATH lookup, last resort
		`powershell`,
	}
}

// killPidsTree kills every pid in the list (and its descendants on
// Windows via taskkill /T /F, or just the pid via kill -9 on Unix).
// Failures are swallowed — best-effort cleanup.
//
// Same PATH caveat as listenersOnPort: this Windows machine's
// PowerShell session doesn't have C:\Windows\System32 on PATH, so a
// bare `taskkill` invocation from Go's exec fails silently. We probe
// canonical paths before falling back to PATH.
func killPidsTree(pids []int) {
	for _, pid := range pids {
		if pid <= 0 {
			continue
		}
		var cmd *exec.Cmd
		if isWindows() {
			tk := firstExisting(taskkillCandidates())
			if tk == "" {
				// last-resort: try PATH
				tk = "taskkill"
			}
			cmd = exec.Command(tk, "/T", "/F", "/PID", strconv.Itoa(pid))
		} else {
			k := firstExisting([]string{"/bin/kill", "/usr/bin/kill", "kill"})
			if k == "" {
				k = "kill"
			}
			cmd = exec.Command(k, "-9", strconv.Itoa(pid))
		}
		_, _ = cmd.CombinedOutput()
	}
}

// taskkillCandidates returns the list of paths to try when invoking
// taskkill.exe on Windows. Order: PSHOME, System32, Sysnative, PATH.
func taskkillCandidates() []string {
	env := os.Getenv("SystemRoot")
	if env == "" {
		env = `C:\Windows`
	}
	system32 := env + `\System32`
	return []string{
		system32 + `\taskkill.exe`,
		env + `\Sysnative\taskkill.exe`, // 32-bit taskkill on 64-bit OS
		`C:\Windows\System32\taskkill.exe`,
		`C:\Windows\Sysnative\taskkill.exe`,
		`taskkill.exe`, // PATH lookup, last resort
		`taskkill`,
	}
}

// firstExisting returns the first path in the list that exists as a
// file on disk, or "" if none match.
func firstExisting(paths []string) string {
	for _, p := range paths {
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

// plural returns "s" for n != 1. Tiny helper to keep messages tidy.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// joinInts formats []int as a comma-separated string ("123, 456, 789").
func joinInts(ns []int) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = strconv.Itoa(n)
	}
	return out
}
