package orchestrator

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/YunBright/ClearTrade/tools/devctl/internal/ui"
	"github.com/fatih/color"
)

// Docker is a thin wrapper around `docker compose ...` for the two
// data services. It is intentionally narrow: we only know how to bring
// them up, stop them, restart them, and report their status.
type Docker struct {
	binary string // "docker"
	root   string // path to docker-compose.yml
}

// NewDocker constructs a Docker wrapper.
func NewDocker(binary, root string) *Docker {
	return &Docker{binary: binary, root: root}
}

// compose runs `docker compose -f <root> <args...>` and returns
// combined stdout/stderr.
func (d *Docker) compose(ctx context.Context, args ...string) (string, error) {
	full := append([]string{"compose", "-f", d.root}, args...)
	cmd := exec.CommandContext(ctx, d.binary, full...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	out := buf.String()
	if err != nil {
		return out, fmt.Errorf("%w: %s", err, strings.TrimSpace(out))
	}
	return out, nil
}

// Up brings the data services up in the background. We deliberately
// do NOT pass `--build`; the backend lives on the host.
func (d *Docker) Up(ctx context.Context, services ...string) error {
	args := []string{"up", "-d"}
	args = append(args, services...)
	_, err := d.compose(ctx, args...)
	return err
}

// Stop stops the data services (containers preserved, data intact).
func (d *Docker) Stop(ctx context.Context, services ...string) error {
	args := []string{"stop"}
	args = append(args, services...)
	_, err := d.compose(ctx, args...)
	return err
}

// Down removes the data services and (if withVolumes) the volumes.
func (d *Docker) Down(ctx context.Context, withVolumes bool, services ...string) error {
	args := []string{"down"}
	if withVolumes {
		args = append(args, "-v")
	}
	args = append(args, services...)
	_, err := d.compose(ctx, args...)
	return err
}

// Restart restarts the data services.
func (d *Docker) Restart(ctx context.Context, services ...string) error {
	args := []string{"restart"}
	args = append(args, services...)
	_, err := d.compose(ctx, args...)
	return err
}

// composePSRow is the subset of `docker compose ps --format json` we
// care about.
type composePSRow struct {
	Service  string `json:"Service"`
	State    string `json:"State"`
	Health   string `json:"Health"`
	ExitCode int    `json:"ExitCode"`
}

// ServiceStatus represents the runtime state of a docker compose
// service.
type ServiceStatus struct {
	Running bool
	Healthy bool
	State   string
	Health  string
}

// Status reports whether each of the requested services is running
// and (where applicable) healthy.
func (d *Docker) Status(ctx context.Context, services ...string) (map[string]ServiceStatus, error) {
	out, err := d.compose(ctx, "ps", "--format", "json")
	if err != nil {
		// `compose ps` returns non-zero if no services are running
		// — treat that as "nothing running" rather than an error.
		if strings.Contains(err.Error(), "no container") || strings.Contains(out, "no such service") {
			return map[string]ServiceStatus{}, nil
		}
		return nil, err
	}

	result := make(map[string]ServiceStatus, len(services))
	for _, svc := range services {
		result[svc] = ServiceStatus{Running: false}
	}

	// docker compose ps prints one JSON object per line.
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var row composePSRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			continue
		}
		status, ok := result[row.Service]
		if !ok {
			continue
		}
		status.State = row.State
		status.Health = row.Health
		status.Running = strings.Contains(strings.ToLower(row.State), "running") || strings.Contains(strings.ToLower(row.State), "up")
		status.Healthy = strings.EqualFold(row.Health, "healthy")
		result[row.Service] = status
	}
	return result, nil
}

// WaitHealthy polls the service status until all requested services
// are running & healthy, or the timeout elapses.
func (d *Docker) WaitHealthy(ctx context.Context, timeout time.Duration, services ...string) error {
	deadline := time.Now().Add(timeout)
	tick := time.NewTicker(1 * time.Second)
	defer tick.Stop()

	c := color.New(color.FgCyan)
	fmt.Fprintf(color.Error, "  %s waiting for %s to be healthy...\n", c.Sprint("⏳"), strings.Join(services, ", "))

	lastState := ""
	for {
		stat, err := d.Status(ctx, services...)
		if err == nil {
			all := true
			brief := make([]string, 0, len(services))
			for _, svc := range services {
				s := stat[svc]
				if !s.Running || (s.Health != "" && !s.Healthy) {
					all = false
				}
				brief = append(brief, fmt.Sprintf("%s=%s/%s", svc, s.State, s.Health))
			}
			cur := strings.Join(brief, " ")
			if cur != lastState {
				fmt.Fprintf(color.Error, "    %s\n", ui.Dim(cur))
				lastState = cur
			}
			if all {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("timeout waiting for services to be healthy")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}
