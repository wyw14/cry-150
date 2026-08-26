package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

type Store struct {
	mu         sync.Mutex
	path       string
	next       uint64
	lastByZone map[string]uint64
}

func Open(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("journal path is empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create journal directory: %w", err)
	}
	store := &Store{path: path, next: 1, lastByZone: make(map[string]uint64)}
	events, err := store.readAllUnlocked()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	for _, event := range events {
		if event.Sequence >= store.next {
			store.next = event.Sequence + 1
		}
		store.lastByZone[event.ZoneID] = event.Sequence
	}
	return store, nil
}

func (s *Store) Append(event Event) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	event.Sequence = s.next
	if err := event.Validate(); err != nil {
		return Event{}, err
	}
	handle, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return Event{}, fmt.Errorf("open journal: %w", err)
	}
	encoded, err := json.Marshal(event)
	if err == nil {
		encoded = append(encoded, '\n')
		_, err = handle.Write(encoded)
	}
	if syncErr := handle.Sync(); err == nil {
		err = syncErr
	}
	if closeErr := handle.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return Event{}, fmt.Errorf("append journal event: %w", err)
	}
	s.next++
	s.lastByZone[event.ZoneID] = event.Sequence
	return event, nil
}

func (s *Store) List(zoneID string, after uint64, limit int) ([]Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	events, err := s.readAllUnlocked()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Event{}, nil
		}
		return nil, err
	}
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	result := make([]Event, 0, limit)
	for _, event := range events {
		if event.Sequence <= after || zoneID != "" && event.ZoneID != zoneID {
			continue
		}
		result = append(result, event)
		if len(result) == limit {
			break
		}
	}
	return result, nil
}

func (s *Store) LastSequence(zoneID string) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastByZone[zoneID]
}

func (s *Store) Path() string {
	return s.path
}

func (s *Store) readAllUnlocked() ([]Event, error) {
	handle, err := os.Open(s.path)
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	reader := bufio.NewReader(handle)
	result := make([]Event, 0)
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			var event Event
			if err := json.Unmarshal(line, &event); err != nil {
				return nil, fmt.Errorf("decode journal line %d: %w", len(result)+1, err)
			}
			if err := event.Validate(); err != nil {
				return nil, fmt.Errorf("validate journal line %d: %w", len(result)+1, err)
			}
			result = append(result, event)
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("read journal: %w", readErr)
		}
	}
	return result, nil
}
