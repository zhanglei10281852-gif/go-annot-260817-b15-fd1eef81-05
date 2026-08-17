// Package store manages checkpoint persistence for the simulation pipeline.
// Each pipeline step writes its intermediate result as a JSON file using an
// atomic write (temp file + rename). On restart, the pipeline checks which
// steps already have valid checkpoints and resumes from the latest one,
// avoiding a full recomputation.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Store manages checkpoint files in a single directory.
type Store struct {
	dir string
	mu  sync.Mutex
}

// New creates a Store rooted at dir, creating the directory if necessary.
func New(dir string) (*Store, error) {
	if dir == "" {
		return nil, fmt.Errorf("store: directory path is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("store: mkdir %s: %w", dir, err)
	}
	return &Store{dir: dir}, nil
}

// Dir returns the checkpoint directory path.
func (s *Store) Dir() string { return s.dir }

// stepPath returns the full path for a given step's checkpoint file.
func (s *Store) stepPath(step string) string {
	return filepath.Join(s.dir, fmt.Sprintf("checkpoint_%s.json", step))
}

// Save atomically writes data as JSON to the step's checkpoint file.
// The write is atomic: data is first written to a temporary file and then
// renamed, so a partial write (e.g. due to a power failure) never leaves a
// corrupt checkpoint that would be mistaken for a completed step.
func (s *Store) Save(step string, data any) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("store: marshal step %s: %w", step, err)
	}

	final := s.stepPath(step)
	tmp := final + ".tmp"

	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("store: write temp %s: %w", step, err)
	}
	if err := os.Rename(tmp, final); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("store: rename %s: %w", step, err)
	}
	return nil
}

// Load reads and unmarshals the checkpoint for step into target.
func (s *Store) Load(step string, target any) error {
	path := s.stepPath(step)
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("store: load step %s: %w", step, err)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("store: unmarshal step %s: %w", step, err)
	}
	return nil
}

// Has reports whether a valid (non-empty) checkpoint exists for step.
func (s *Store) Has(step string) bool {
	info, err := os.Stat(s.stepPath(step))
	if err != nil {
		return false
	}
	return info.Size() > 0
}

// Clean removes every checkpoint file in the store directory.
func (s *Store) Clean() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return fmt.Errorf("store: clean %s: %w", s.dir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasPrefix(e.Name(), "checkpoint_") {
			continue
		}
		if err := os.Remove(filepath.Join(s.dir, e.Name())); err != nil {
			return fmt.Errorf("store: clean %s: %w", e.Name(), err)
		}
	}
	return nil
}

// Steps returns the names of all completed steps, sorted alphabetically.
// The numeric prefix in step names ensures chronological order.
func (s *Store) Steps() ([]string, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var steps []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "checkpoint_") {
			continue
		}
		name := strings.TrimPrefix(e.Name(), "checkpoint_")
		name = strings.TrimSuffix(name, ".json")
		steps = append(steps, name)
	}
	return steps, nil
}
