package supply

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type State struct {
	mu      sync.RWMutex
	outputs map[string]model.EquipmentStatus
	now     func() time.Time
}

func NewState(now func() time.Time) *State {
	if now == nil {
		now = time.Now
	}
	return &State{outputs: make(map[string]model.EquipmentStatus), now: now}
}

func (s *State) Apply(zoneID, fanID string, output float64) (model.EquipmentStatus, error) {
	if zoneID == "" || fanID == "" {
		return model.EquipmentStatus{}, fmt.Errorf("supply identity is incomplete")
	}
	if output < 0 || output > 100 {
		return model.EquipmentStatus{}, fmt.Errorf("supply output %.2f is outside range", output)
	}
	status := model.EquipmentStatus{
		ID: fanID, ZoneID: zoneID, Kind: "supply-fan", State: "running",
		Output: output, Limit: 100, ObservedAt: s.now().UTC(),
	}
	s.mu.Lock()
	s.outputs[fanID] = status
	s.mu.Unlock()
	return status, nil
}

func (s *State) All() []model.EquipmentStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.EquipmentStatus, 0, len(s.outputs))
	for _, status := range s.outputs {
		result = append(result, status)
	}
	return result
}

func (s *State) Stop(fanID string) (model.EquipmentStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	status, ok := s.outputs[fanID]
	if !ok {
		return model.EquipmentStatus{}, fmt.Errorf("supply fan %s is unknown", fanID)
	}
	status.State = "stopped"
	status.Output = 0
	status.ObservedAt = s.now().UTC()
	s.outputs[fanID] = status
	return status, nil
}
