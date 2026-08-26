package pressure

import (
	"context"
	"fmt"

	"github.com/wyw14/cry-150/internal/model"
)

type ZoneSource interface {
	Get(string) (model.ZoneSnapshot, bool)
}

type Integration struct {
	zones ZoneSource
	state *State
	guard *Guard
}

func NewIntegration(zones ZoneSource, state *State, guard *Guard) *Integration {
	return &Integration{zones: zones, state: state, guard: guard}
}

func (i *Integration) SyncZone(zoneID string) error {
	snapshot, ok := i.zones.Get(zoneID)
	if !ok {
		return fmt.Errorf("zone %s is unknown", zoneID)
	}
	for _, room := range snapshot.Rooms {
		i.state.Update(room)
	}
	return nil
}

func (i *Integration) AccessReady(zoneID string) (model.ZoneSnapshot, error) {
	snapshot, ok := i.zones.Get(zoneID)
	if !ok {
		return model.ZoneSnapshot{}, fmt.Errorf("zone %s is unknown", zoneID)
	}
	if err := i.guard.Check(snapshot); err != nil {
		return model.ZoneSnapshot{}, err
	}
	return snapshot, nil
}

func (i *Integration) Watch(ctx context.Context) (<-chan model.RoomSnapshot, error) {
	return i.state.Watch(ctx, 16)
}

func (i *Integration) Interlocks(zoneID string) ([]model.InterlockStatus, error) {
	snapshot, ok := i.zones.Get(zoneID)
	if !ok {
		return nil, fmt.Errorf("zone %s is unknown", zoneID)
	}
	return i.guard.Interlocks(snapshot), nil
}
