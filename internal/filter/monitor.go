package filter

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
)

type Monitor struct {
	state *State
	now   func() time.Time
}

func NewMonitor(state *State, now func() time.Time) *Monitor {
	if now == nil {
		now = time.Now
	}
	return &Monitor{state: state, now: now}
}

func (m *Monitor) Observe(ctx context.Context, zoneID, filterID string, differential float64) (model.EquipmentStatus, *model.Incident, error) {
	select {
	case <-ctx.Done():
		return model.EquipmentStatus{}, nil, ctx.Err()
	default:
	}
	status, err := m.state.Observe(zoneID, filterID, differential)
	if err != nil {
		return model.EquipmentStatus{}, nil, err
	}
	if status.State != "overpressure" {
		return status, nil, nil
	}
	incident := &model.Incident{
		ID: uuid.NewString(), ZoneID: zoneID, Severity: model.SeverityCritical,
		Source: filterID, Message: fmt.Sprintf("filter differential %.2f exceeds %.2f", differential, status.Limit),
		Active: true, OccurredAt: m.now().UTC(),
	}
	return status, incident, nil
}

func (m *Monitor) Equipment() []model.EquipmentStatus {
	return m.state.All()
}
