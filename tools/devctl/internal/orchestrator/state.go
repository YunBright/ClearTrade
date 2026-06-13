package orchestrator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// ServiceState captures the runtime status of a single service that
// devctl manages. We persist this to .devctl/state.json so subsequent
// invocations (`status`, `down`) know what's still alive.
type ServiceState struct {
	PID       int       `json:"pid"`
	Port      int       `json:"port"`
	StartedAt time.Time `json:"startedAt"`
	Healthy   bool      `json:"healthy"`
}

// State is the full persisted runtime state.
type State struct {
	mu       sync.Mutex
	path     string
	Backend  *ServiceState `json:"backend,omitempty"`
	Frontend *ServiceState `json:"frontend,omitempty"`
	Postgres *ServiceState `json:"postgres,omitempty"`
	Redis    *ServiceState `json:"redis,omitempty"`
}

// LoadState reads the persisted state from <stateDir>/state.json.
// Missing file is not an error; we just return an empty State.
func LoadState(stateDir string) (*State, error) {
	s := &State{path: filepath.Join(stateDir, "state.json")}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	return s, nil
}

// Save writes the state to disk atomically.
func (s *State) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// SetBackend / SetFrontend / etc. update the relevant field.
func (s *State) SetBackend(v *ServiceState) { s.mu.Lock(); s.Backend = v; s.mu.Unlock() }
func (s *State) SetFrontend(v *ServiceState) { s.mu.Lock(); s.Frontend = v; s.mu.Unlock() }
func (s *State) SetPostgres(v *ServiceState) { s.mu.Lock(); s.Postgres = v; s.mu.Unlock() }
func (s *State) SetRedis(v *ServiceState)    { s.mu.Lock(); s.Redis = v; s.mu.Unlock() }

// Clear empties the state (used on `devctl down`).
func (s *State) Clear() {
	s.mu.Lock()
	s.Backend = nil
	s.Frontend = nil
	s.Postgres = nil
	s.Redis = nil
	s.mu.Unlock()
}
