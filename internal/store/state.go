package store

import (
	"os"
	"path/filepath"
)

// SaveState persists an arbitrary runtime state value under a stable key.
func (s *Store) SaveState(key string, v any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSON(s.path("state", key+".json"), v)
}

// LoadState reads a previously saved state value.
func (s *Store) LoadState(key string, v any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readJSON(s.path("state", key+".json"), v)
}

// StateKeys lists every persisted state key.
func (s *Store) StateKeys() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir := s.path("state")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if filepath.Ext(name) == ".json" {
			keys = append(keys, name[:len(name)-len(".json")])
		}
	}
	return keys, nil
}
