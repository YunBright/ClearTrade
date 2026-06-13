package orchestrator

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnsureLocalProxy makes sure the frontend's proxy.conf.json points at
// the host backend (:8080) rather than the docker-network hostname
// (cleartrade-backend:8080). The original file is untouched; we write
// a side-by-side `proxy.conf.local.json` and return its path. If no
// proxy.conf.json exists, we return an empty string — the frontend will
// then use its default `ng serve` behaviour.
func EnsureLocalProxy(frontendDir string) (string, error) {
	src := filepath.Join(frontendDir, "proxy.conf.json")
	dst := filepath.Join(frontendDir, "proxy.conf.local.json")

	in, err := os.Open(src)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	defer in.Close()

	var data map[string]any
	if err := json.NewDecoder(in).Decode(&data); err != nil {
		return "", fmt.Errorf("parse %s: %w", src, err)
	}

	rewriteTargets(data)

	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer out.Close()

	w := bufio.NewWriter(out)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		return "", err
	}
	if err := w.Flush(); err != nil {
		return "", err
	}
	return dst, nil
}

// rewriteTargets walks the (small) proxy.conf.json structure and
// replaces docker-network hostnames with localhost. We only touch
// known keys: /api and any string field that contains
// "cleartrade-backend".
func rewriteTargets(node any) {
	switch n := node.(type) {
	case map[string]any:
		for k, v := range n {
			if k == "target" {
				if s, ok := v.(string); ok && strings.Contains(s, "cleartrade-backend") {
					n[k] = "http://localhost:8080"
				}
			} else {
				rewriteTargets(v)
			}
		}
	case []any:
		for _, v := range n {
			rewriteTargets(v)
		}
	}
}
