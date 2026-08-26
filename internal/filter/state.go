package filter

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type State struct {
	mu        sync.RWMutex
	status    map[string]model.EquipmentStatus
	threshold float64
	now       func() time.Time
}

func NewState(threshold float64, now func() time.Time) (*State, error) {
	if threshold <= 0 {
		return nil, fmt.Errorf("filter threshold must be positive")
	}
	if now == nil {
		now = time.Now
	}
	return &State{status: make(map[string]model.EquipmentStatus), threshold: threshold, now: now}, nil
}

func (s *State) Observe(zoneID, filterID string, differential float64) (model.EquipmentStatus, error) {
	if zoneID == "" || filterID == "" {
		return model.EquipmentStatus{}, fmt.Errorf("filter identity is incomplete")
	}
	state := "normal"
	if differential >= s.threshold {
		state = "overpressure"
	}
	status := model.EquipmentStatus{
		ID: filterID, ZoneID: zoneID, Kind: "hepa-filter", State: state,
		Output: differential, Limit: s.threshold, ObservedAt: s.now().UTC(),
	}
	s.mu.Lock()
	s.status[filterID] = status
	s.mu.Unlock()
	return status, nil
}

func (s *State) Get(filterID string) (model.EquipmentStatus, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	status, ok := s.status[filterID]
	return status, ok
}

func (s *State) All() []model.EquipmentStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.EquipmentStatus, 0, len(s.status))
	for _, status := range s.status {
		result = append(result, status)
	}
	return result
}
