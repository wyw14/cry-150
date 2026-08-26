package pressure

import (
	"context"
	"fmt"
	"sync"

	"github.com/wyw14/cry-150/internal/model"
)

type State struct {
	mu          sync.RWMutex
	rooms       map[string]model.RoomSnapshot
	watchers    map[uint64]chan model.RoomSnapshot
	nextWatcher uint64
}

func NewState() *State {
	return &State{
		rooms:    make(map[string]model.RoomSnapshot),
		watchers: make(map[uint64]chan model.RoomSnapshot),
	}
}

func (s *State) Update(room model.RoomSnapshot) {
	s.mu.Lock()
	s.rooms[room.ID] = room
	watchers := make([]chan model.RoomSnapshot, 0, len(s.watchers))
	for _, watcher := range s.watchers {
		watchers = append(watchers, watcher)
	}
	s.mu.Unlock()
	for _, watcher := range watchers {
		select {
		case watcher <- room:
		default:
		}
	}
}

func (s *State) Room(id string) (model.RoomSnapshot, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	room, ok := s.rooms[id]
	return room, ok
}

func (s *State) Rooms() map[string]model.RoomSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]model.RoomSnapshot, len(s.rooms))
	for id, room := range s.rooms {
		result[id] = room
	}
	return result
}

func (s *State) Watch(ctx context.Context, buffer int) (<-chan model.RoomSnapshot, error) {
	if ctx == nil {
		return nil, fmt.Errorf("watch context is nil")
	}
	if buffer < 1 {
		buffer = 1
	}
	s.mu.Lock()
	if len(s.watchers) >= 64 {
		s.mu.Unlock()
		return nil, fmt.Errorf("subscription capacity exceeded")
	}
	s.nextWatcher++
	id := s.nextWatcher
	updates := make(chan model.RoomSnapshot, buffer)
	s.watchers[id] = updates
	s.mu.Unlock()
	go func() {
		<-ctx.Done()
		s.mu.Lock()
		if current, ok := s.watchers[id]; ok {
			delete(s.watchers, id)
			close(current)
		}
		s.mu.Unlock()
	}()
	return updates, nil
}

func (s *State) WatcherCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.watchers)
}
