package access

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/airlock"
)

type Session struct {
	ID          string    `json:"id"`
	ZoneID      string    `json:"zone_id"`
	RoomID      string    `json:"room_id"`
	Generation  uint64    `json:"generation"`
	State       string    `json:"state"`
	Attempts    int       `json:"attempts"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
	LastError   string    `json:"last_error,omitempty"`
}

type State struct {
	mu       sync.RWMutex
	sessions map[string]Session
	now      func() time.Time
}

func NewState(now func() time.Time) *State {
	if now == nil {
		now = time.Now
	}
	return &State{sessions: make(map[string]Session), now: now}
}

func (s *State) Begin(zoneID, roomID string, generation uint64) (Session, error) {
	if zoneID == "" || roomID == "" || generation == 0 {
		return Session{}, fmt.Errorf("access session identity is incomplete")
	}
	session := Session{
		ID:         uuid.NewString(),
		ZoneID:     zoneID,
		RoomID:     roomID,
		Generation: generation,
		State:      "pending",
		StartedAt:  s.now().UTC(),
	}
	s.mu.Lock()
	s.sessions[session.ID] = session
	s.mu.Unlock()
	return session, nil
}

func (s *State) Attempt(sessionID string, err error) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[sessionID]
	if !ok {
		return Session{}, fmt.Errorf("access session %s is unknown", sessionID)
	}
	session.Attempts++
	if err != nil {
		session.LastError = err.Error()
		if errors.Is(err, context.DeadlineExceeded) {
			session.State = "retrying"
		} else {
			session.State = "blocked"
		}
	} else {
		session.LastError = ""
		session.State = "moving"
	}
	s.sessions[sessionID] = session
	return session, nil
}

func (s *State) Complete(sessionID, state string) (Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[sessionID]
	if !ok {
		return Session{}, fmt.Errorf("access session %s is unknown", sessionID)
	}
	session.State = state
	session.CompletedAt = s.now().UTC()
	s.sessions[sessionID] = session
	return session, nil
}

func (s *State) Get(sessionID string) (Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[sessionID]
	return session, ok
}

func (s *State) Active() []Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Session, 0)
	for _, session := range s.sessions {
		if session.CompletedAt.IsZero() {
			result = append(result, session)
		}
	}
	return result
}

func IsRetryable(err error) bool {
	return airlock.RetryableDoorFailure(err)
}
