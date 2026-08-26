package permit

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-150/internal/model"
)

type State struct {
	mu        sync.RWMutex
	decisions map[string]model.PermitDecision
}

func NewState() *State {
	return &State{decisions: make(map[string]model.PermitDecision)}
}

func (s *State) Publish(decision model.PermitDecision) error {
	if decision.ZoneID == "" || decision.Generation == 0 || decision.SessionID == "" {
		return fmt.Errorf("permit decision identity is incomplete")
	}
	s.mu.Lock()
	s.decisions[decision.ZoneID] = model.ClonePermit(decision)
	s.mu.Unlock()
	return nil
}

func (s *State) Current(zoneID string) (model.PermitDecision, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	decision, ok := s.decisions[zoneID]
	return model.ClonePermit(decision), ok
}

func (s *State) AllowAccess(zoneID string, generation uint64) error {
	decision, ok := s.Current(zoneID)
	if !ok {
		return fmt.Errorf("zone %s has no permit decision", zoneID)
	}
	if decision.Generation != generation {
		return fmt.Errorf("zone %s permit generation %d does not match %d", zoneID, decision.Generation, generation)
	}
	if !decision.Allowed {
		return fmt.Errorf("zone %s permit is blocked: %v", zoneID, decision.Failed)
	}
	return nil
}

func (s *State) All() []model.PermitDecision {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.PermitDecision, 0, len(s.decisions))
	for _, decision := range s.decisions {
		result = append(result, model.ClonePermit(decision))
	}
	return result
}
