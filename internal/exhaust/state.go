package exhaust

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type ActuatorState struct {
	Equipment model.EquipmentStatus `json:"equipment"`
	Requested float64               `json:"requested"`
	Clamped   bool                  `json:"clamped"`
	Fault     string                `json:"fault,omitempty"`
}

type State struct {
	mu        sync.RWMutex
	actuators map[string]ActuatorState
	now       func() time.Time
}

func NewState(now func() time.Time) *State {
	if now == nil {
		now = time.Now
	}
	return &State{actuators: make(map[string]ActuatorState), now: now}
}

func (s *State) Apply(zoneID, actuatorID string, requested, limit float64) (ActuatorState, error) {
	if zoneID == "" || actuatorID == "" {
		return ActuatorState{}, fmt.Errorf("exhaust actuator identity is incomplete")
	}
	if limit <= 0 || limit > 100 {
		return ActuatorState{}, fmt.Errorf("exhaust limit %.2f is invalid", limit)
	}
	actual := requested
	if actual < 0 {
		actual = 0
	}
	if actual > limit {
		actual = limit
	}
	state := ActuatorState{
		Requested: requested,
		Clamped:   actual != requested,
		Equipment: model.EquipmentStatus{
			ID: actuatorID, ZoneID: zoneID, Kind: "exhaust-fan", State: "running",
			Output: actual, Limit: limit, ObservedAt: s.now().UTC(),
		},
	}
	s.mu.Lock()
	s.actuators[actuatorID] = state
	s.mu.Unlock()
	return state, nil
}

func (s *State) Get(actuatorID string) (ActuatorState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.actuators[actuatorID]
	return state, ok
}

func (s *State) All() []ActuatorState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]ActuatorState, 0, len(s.actuators))
	for _, state := range s.actuators {
		result = append(result, state)
	}
	return result
}
