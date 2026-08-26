package zone

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
)

type State struct {
	mu            sync.RWMutex
	zones         map[string]model.ZoneSnapshot
	prerequisites map[string][]string
	now           func() time.Time
}

func NewState(now func() time.Time) *State {
	if now == nil {
		now = time.Now
	}
	return &State{
		zones:         make(map[string]model.ZoneSnapshot),
		prerequisites: make(map[string][]string),
		now:           now,
	}
}

func (s *State) Register(id, name string, rooms []model.RoomSnapshot, prerequisites []string) (model.ZoneSnapshot, error) {
	if id == "" || name == "" {
		return model.ZoneSnapshot{}, fmt.Errorf("zone id and name are required")
	}
	if len(rooms) == 0 {
		return model.ZoneSnapshot{}, fmt.Errorf("zone %s has no rooms", id)
	}
	roomMap := make(map[string]model.RoomSnapshot, len(rooms))
	for _, room := range rooms {
		if room.ID == "" {
			return model.ZoneSnapshot{}, fmt.Errorf("zone %s has a room without id", id)
		}
		if _, exists := roomMap[room.ID]; exists {
			return model.ZoneSnapshot{}, fmt.Errorf("zone %s has duplicate room %s", id, room.ID)
		}
		roomMap[room.ID] = room
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.zones[id]; exists {
		return model.ZoneSnapshot{}, fmt.Errorf("zone %s already exists", id)
	}
	now := s.now().UTC()
	snapshot := model.ZoneSnapshot{
		ID:         id,
		Name:       name,
		Mode:       model.ZoneRestricted,
		SessionID:  uuid.NewString(),
		Generation: 1,
		Revision:   uuid.NewString(),
		Rooms:      roomMap,
		UpdatedAt:  now,
	}
	s.zones[id] = snapshot
	s.prerequisites[id] = model.CloneStrings(prerequisites)
	return model.CloneZone(snapshot), nil
}

func (s *State) Transition(id string, target model.ZoneMode) (model.ZoneSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.zones[id]
	if !ok {
		return model.ZoneSnapshot{}, fmt.Errorf("zone %s is unknown", id)
	}
	if err := model.ValidateTransition(current.Mode, target); err != nil {
		return model.ZoneSnapshot{}, err
	}
	if target == model.ZoneOccupied && current.Mode == model.ZoneReleased || target == model.ZoneSealed && current.Mode != model.ZoneSealed {
		current.Generation++
		current.SessionID = uuid.NewString()
	}
	current.Mode = target
	current.Revision = uuid.NewString()
	current.UpdatedAt = s.now().UTC()
	s.zones[id] = current
	return model.CloneZone(current), nil
}

func (s *State) SetRoom(id string, room model.RoomSnapshot) (model.ZoneSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.zones[id]
	if !ok {
		return model.ZoneSnapshot{}, fmt.Errorf("zone %s is unknown", id)
	}
	if _, ok := current.Rooms[room.ID]; !ok {
		return model.ZoneSnapshot{}, fmt.Errorf("room %s is not part of zone %s", room.ID, id)
	}
	current.Rooms[room.ID] = room
	current.Revision = uuid.NewString()
	current.UpdatedAt = s.now().UTC()
	s.zones[id] = current
	return model.CloneZone(current), nil
}

func (s *State) Get(id string) (model.ZoneSnapshot, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	current, ok := s.zones[id]
	return model.CloneZone(current), ok
}

func (s *State) All() map[string]model.ZoneSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.CloneZones(s.zones)
}

func (s *State) IDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.zones))
	for id := range s.zones {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (s *State) Prerequisites(id string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return model.CloneStrings(s.prerequisites[id])
}

func (s *State) SetPrerequisites(id string, prerequisites []string) error {
	if len(prerequisites) == 0 {
		return fmt.Errorf("zone %s prerequisites are empty", id)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.zones[id]; !ok {
		return fmt.Errorf("zone %s is unknown", id)
	}
	s.prerequisites[id] = model.CloneStrings(prerequisites)
	return nil
}

func (s *State) Restore(zones map[string]model.ZoneSnapshot) error {
	if len(zones) == 0 {
		return fmt.Errorf("cannot restore empty zone set")
	}
	copyZones := model.CloneZones(zones)
	for id, snapshot := range copyZones {
		if id == "" || snapshot.ID != id || snapshot.Generation == 0 {
			return fmt.Errorf("invalid restored zone %q", id)
		}
	}
	s.mu.Lock()
	s.zones = copyZones
	s.mu.Unlock()
	return nil
}
