package zone

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type SealStatus struct {
	ZoneID     string    `json:"zone_id"`
	SessionID  string    `json:"session_id"`
	Generation uint64    `json:"generation"`
	Closed     bool      `json:"closed"`
	VerifiedAt time.Time `json:"verified_at"`
	OpenDoors  []string  `json:"open_doors"`
}

type Sealer struct {
	mu     sync.RWMutex
	state  *State
	status map[string]SealStatus
	now    func() time.Time
}

func NewSealer(state *State, now func() time.Time) *Sealer {
	if now == nil {
		now = time.Now
	}
	return &Sealer{state: state, status: make(map[string]SealStatus), now: now}
}

func (s *Sealer) Verify(ctx context.Context, zoneID string) (SealStatus, error) {
	select {
	case <-ctx.Done():
		return SealStatus{}, ctx.Err()
	default:
	}
	snapshot, ok := s.state.Get(zoneID)
	if !ok {
		return SealStatus{}, fmt.Errorf("zone %s is unknown", zoneID)
	}
	open := make([]string, 0)
	for _, room := range snapshot.Rooms {
		if room.InnerDoor != model.DoorClosed {
			open = append(open, room.ID+":inner")
		}
		if room.OuterDoor != model.DoorClosed {
			open = append(open, room.ID+":outer")
		}
	}
	status := SealStatus{
		ZoneID:     zoneID,
		SessionID:  snapshot.SessionID,
		Generation: snapshot.Generation,
		Closed:     len(open) == 0,
		VerifiedAt: s.now().UTC(),
		OpenDoors:  open,
	}
	s.mu.Lock()
	s.status[zoneID] = status
	s.mu.Unlock()
	return status, nil
}

func (s *Sealer) Last(zoneID string) (SealStatus, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	status, ok := s.status[zoneID]
	status.OpenDoors = model.CloneStrings(status.OpenDoors)
	return status, ok
}

func (s *Sealer) Seal(ctx context.Context, zoneID, actor string) (model.ZoneSnapshot, error) {
	status, err := s.Verify(ctx, zoneID)
	if err != nil {
		return model.ZoneSnapshot{}, err
	}
	if !status.Closed {
		return model.ZoneSnapshot{}, fmt.Errorf("zone %s has open doors: %v", zoneID, status.OpenDoors)
	}
	return s.state.Transition(zoneID, model.ZoneSealed)
}
