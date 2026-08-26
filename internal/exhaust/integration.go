package exhaust

import (
	"context"
	"fmt"
	"sync"

	"github.com/wyw14/cry-150/internal/model"
)

type Integration struct {
	controller *Controller
	mu         sync.RWMutex
	decon      map[string]bool
}

func NewIntegration(controller *Controller) *Integration {
	return &Integration{controller: controller, decon: make(map[string]bool)}
}

func (i *Integration) StartDeconExhaust(ctx context.Context, zoneID string, output float64) (ActuatorState, error) {
	if zoneID == "" {
		return ActuatorState{}, fmt.Errorf("decon exhaust zone is empty")
	}
	result := model.ControlResult{ZoneID: zoneID, ExhaustPercent: output, SupplyPercent: 0}
	state, err := i.controller.Balance(ctx, result)
	if err != nil {
		return ActuatorState{}, err
	}
	i.mu.Lock()
	i.decon[zoneID] = true
	i.mu.Unlock()
	return state, nil
}

func (i *Integration) StopDeconExhaust(zoneID string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.decon[zoneID] {
		return fmt.Errorf("zone %s has no decon exhaust session", zoneID)
	}
	delete(i.decon, zoneID)
	_, err := i.controller.state.Apply(zoneID, zoneID+":exhaust", 0, i.controller.limit)
	return err
}

func (i *Integration) Active(zoneID string) bool {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.decon[zoneID]
}
