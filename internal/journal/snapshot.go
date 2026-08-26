package journal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/wyw14/cry-150/internal/model"
)

type SnapshotStore struct {
	mu   sync.Mutex
	path string
}

func NewSnapshotStore(path string) *SnapshotStore {
	return &SnapshotStore{path: path}
}

func (s *SnapshotStore) Save(envelope model.RecoveryEnvelope) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := envelope.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create snapshot directory: %w", err)
	}
	encoded, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal snapshot: %w", err)
	}
	encoded = append(encoded, '\n')
	temporary := s.path + ".tmp"
	if err := os.WriteFile(temporary, encoded, 0o644); err != nil {
		return fmt.Errorf("write snapshot temporary file: %w", err)
	}
	if err := os.Rename(temporary, s.path); err != nil {
		return fmt.Errorf("replace snapshot: %w", err)
	}
	return nil
}

func (s *SnapshotStore) Load() (model.RecoveryEnvelope, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	encoded, err := os.ReadFile(s.path)
	if err != nil {
		return model.RecoveryEnvelope{}, err
	}
	var envelope model.RecoveryEnvelope
	if err := json.Unmarshal(encoded, &envelope); err != nil {
		return model.RecoveryEnvelope{}, fmt.Errorf("decode snapshot: %w", err)
	}
	if err := envelope.Validate(); err != nil {
		return model.RecoveryEnvelope{}, err
	}
	return envelope, nil
}

func (s *SnapshotStore) Path() string {
	return s.path
}
