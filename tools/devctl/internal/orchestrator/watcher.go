package orchestrator

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/config"
	"github.com/YunBright/ClearTrade/tools/devctl/internal/ui"
	"github.com/fatih/color"
	"github.com/fsnotify/fsnotify"
)

// Watcher is the fsnotify-based file watcher for the backend. It
// triggers a debounced callback whenever a Go source file (or
// go.mod / go.sum) changes under backend/.
type Watcher struct {
	cfg  *config.Config
	fs   *fsnotify.Watcher
	emit func(changed []string) // debounced rebuild hook, receives changed file relpaths
}

// NewWatcher constructs a Watcher. `emit` is invoked (with debounce)
// when a change is detected, receiving the deduplicated list of
// changed file paths (relative to project root) collected during the
// debounce window.
func NewWatcher(cfg *config.Config, emit func(changed []string)) *Watcher {
	return &Watcher{cfg: cfg, emit: emit}
}

// Run blocks until ctx is cancelled, watching backend/ for changes.
func (w *Watcher) Run(ctx context.Context) error {
	fs, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	w.fs = fs
	defer fs.Close()

	// Watch the backend tree recursively. We can't pass
	// fsnotify.Add("*"); we have to add directories.
	if err := w.addRecursive(w.cfg.BackendDir); err != nil {
		return err
	}
	// Also watch go.mod / go.sum at the backend root, just in case
	// (they should already be covered by the recursive add).
	_ = fs.Add(w.cfg.BackendDir)

	// Debouncer: collect events into a channel, flush after
	// cfg.Debounce of quiet time. While collecting, we also print
	// each file change to the terminal in real time so the user
	// sees something happen even before the rebuild kicks off.
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	pending := make(map[string]struct{}) // dedup set of changed file relpaths

	for {
		select {
		case <-ctx.Done():
			return nil

		case ev, ok := <-fs.Events:
			if !ok {
				return nil
			}
			// New directory created at runtime? Recurse into it so its
			// files generate events too. fsnotify on Windows/Linux
			// doesn't auto-watch newly-created subdirectories; without
			// this, adding a new package under backend/internal/ would
			// silently produce no rebuilds even when the watcher is
			// otherwise healthy.
			if ev.Op&fsnotify.Create == fsnotify.Create {
				if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
					name := filepath.Base(ev.Name)
					if name != "node_modules" && name != ".git" &&
						name != "bin" && name != "dist" {
						if err := w.addRecursive(ev.Name); err != nil {
							fmt.Fprintf(color.Error,
								"[devctl] watch new dir %s: %v\n", ev.Name, err)
						}
					}
				}
			}
			if !w.interesting(ev.Name) {
				continue
			}
			rel := w.relTo(ev.Name)
			// Only print on the FIRST event for this file within
			// the current debounce window — repeated saves of the
			// same file inside 500 ms would otherwise spam.
			if _, seen := pending[rel]; !seen {
				fmt.Fprintf(color.Error, "  %s %s changed\n", ui.Dim("·"), rel)
			}
			pending[rel] = struct{}{}
			timer.Reset(w.cfg.Debounce)

		case <-timer.C:
			if len(pending) > 0 {
				changed := make([]string, 0, len(pending))
				for k := range pending {
					changed = append(changed, k)
				}
				sort.Strings(changed)
				pending = make(map[string]struct{})
				// Run the rebuild hook in a goroutine so a
				// slow build doesn't block the watcher.
				go w.emit(changed)
			}
			// Defensive drain: time.Timer's "Reset after fire" contract
			// requires Stop()+drain to avoid stale ticks racing with
			// the next Reset() (see time package docs). The timer
			// channel has already been read above, so Stop() will
			// return false and the select-with-default is a no-op in
			// the common path — but it closes the rare window where a
			// new event arrives between this case firing and the next
			// Reset, and the old timer's queued tick would otherwise
			// fire spuriously (silently dropping rebuilds in flight).
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}

		case err, ok := <-fs.Errors:
			if !ok {
				return nil
			}
			fmt.Fprintf(color.Error, "[devctl] watcher error: %v\n", err)
		}
	}
}

// addRecursive registers every directory under root with the
// watcher. fsnotify is directory-recursive only on Windows in v1.7;
// on other platforms we walk the tree once at start and re-add as
// directories appear via Events.
//
// Returns an error if NO directories could be registered — that's
// almost always a sign of a misconfigured root or a broken fsnotify
// handle, and silently watching nothing would manifest later as
// "saves don't trigger rebuilds" with no clue why. Individual
// per-directory errors are logged but don't fail the walk: a
// permission-denied subdir shouldn't break the watcher entirely.
func (w *Watcher) addRecursive(root string) error {
	var added, skipped int
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			skipped++
			// Don't blow up if a subdir is missing; the
			// watcher can be re-added later.
			return nil
		}
		if d.IsDir() {
			// Skip heavy / vendor directories.
			name := d.Name()
			if name == "node_modules" || name == ".git" || name == "bin" || name == "dist" {
				return filepath.SkipDir
			}
			if addErr := w.fs.Add(path); addErr != nil {
				skipped++
				fmt.Fprintf(color.Error,
					"[devctl] watch %s: %v\n", path, addErr)
			} else {
				added++
			}
		}
		return nil
	})
	if walkErr != nil {
		return walkErr
	}
	if added == 0 {
		return fmt.Errorf("no directories under %s could be watched (skipped=%d)", root, skipped)
	}
	return nil
}

// interesting filters out events we don't care about (temp editor
// files, etc.). We only react to .go, go.mod, go.sum.
func (w *Watcher) interesting(path string) bool {
	base := filepath.Base(path)

	// Skip editor tempfiles (vim 4913, emacs #foo#, IntelliJ .swp).
	if strings.HasPrefix(base, ".") && !strings.HasPrefix(base, ".env") {
		return false
	}
	if strings.HasSuffix(base, "~") || strings.HasSuffix(base, ".swp") {
		return false
	}
	if strings.Contains(base, "~") {
		return false
	}

	ext := filepath.Ext(path)
	switch ext {
	case ".go", ".mod", ".sum":
		return true
	}
	// Also react to .env changes since backend reads them at start.
	if base == ".env" {
		return true
	}
	return false
}

// relTo turns an absolute event path into a project-root-relative
// display string (forward-slashed for cross-platform clarity).
// Falls back to the original path on any error.
func (w *Watcher) relTo(p string) string {
	rel, err := filepath.Rel(w.cfg.Root, p)
	if err != nil {
		return p
	}
	return filepath.ToSlash(rel)
}
