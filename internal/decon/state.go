package decon

import (
	"fmt"
	"sync"
	"time"
)

type Phase string

const (
	PhasePreparing  Phase = "preparing"
	PhaseDosing     Phase = "dosing"
	PhaseHolding    Phase = "holding"
	PhaseExhausting Phase = "exhausting"
	PhaseComplete   Phase = "complete"
	PhaseFailed     Phase = "failed"
)

type Session struct {
	ID        string    `json:"id"`
	ZoneID    string    `json:"zone_id"`
	Phase     Phase     `json:"phase"`
	Dose      float64   `json:"dose"`
	StartedAt time.Time `json:"started_at"`
	UpdatedAt time.Time `json:"updated_at"`
	LastError string    `json:"last_error,omitempty"`
}

type State struct {
	mu       sync.RWMutex
	sessions map[string]Session
}

func NewState() *State {
	return &State{sessions: make(map[string]Session)}
}

func (s *State) Put(session Session) error {
	if session.ID == "" || session.ZoneID == "" || session.Phase == "" {
		return fmt.Errorf("decon session identity is incomplete")
	}
	s.mu.Lock()
	s.sessions[session.ZoneID] = session
	s.mu.Unlock()
	return nil
}

func (s *State) Get(zoneID string) (Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[zoneID]
	return session, ok
}

func (s *State) All() []Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Session, 0, len(s.sessions))
	for _, session := range s.sessions {
		result = append(result, session)
	}
	return result
}
