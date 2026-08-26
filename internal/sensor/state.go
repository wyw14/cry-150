package sensor

import (
	"fmt"
	"sort"
	"sync"

	"github.com/wyw14/cry-150/internal/model"
)

type State struct {
	mu       sync.RWMutex
	latest   map[string]model.SensorSample
	history  map[string][]model.SensorSample
	capacity int
}

func NewState(capacity int) *State {
	if capacity < 1 {
		capacity = 32
	}
	return &State{latest: make(map[string]model.SensorSample), history: make(map[string][]model.SensorSample), capacity: capacity}
}

func (s *State) Add(sample model.SensorSample) error {
	if sample.ID == "" || sample.SensorID == "" || sample.ZoneID == "" || sample.Sequence == 0 {
		return fmt.Errorf("sensor sample identity is incomplete")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if previous, ok := s.latest[sample.SensorID]; ok && sample.Sequence <= previous.Sequence {
		return fmt.Errorf("sensor %s sequence %d does not follow %d", sample.SensorID, sample.Sequence, previous.Sequence)
	}
	s.latest[sample.SensorID] = sample
	items := append(s.history[sample.SensorID], sample)
	if len(items) > s.capacity {
		items = items[len(items)-s.capacity:]
	}
	s.history[sample.SensorID] = items
	return nil
}

func (s *State) Latest(sensorID string) (model.SensorSample, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sample, ok := s.latest[sensorID]
	return sample, ok
}

func (s *State) Zone(zoneID string) []model.SensorSample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.SensorSample, 0)
	for _, sample := range s.latest {
		if sample.ZoneID == zoneID {
			result = append(result, sample)
		}
	}
	sort.Slice(result, func(a, b int) bool { return result[a].SensorID < result[b].SensorID })
	return result
}

func (s *State) History(sensorID string) []model.SensorSample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.CloneSamples(s.history[sensorID])
}

func (s *State) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.latest)
}
