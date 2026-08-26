package exhaust

import (
	"context"
	"fmt"

	"github.com/wyw14/cry-150/internal/model"
)

type Controller struct {
	state *State
	limit float64
}

func NewController(state *State, limit float64) (*Controller, error) {
	if limit <= 0 || limit > 100 {
		return nil, fmt.Errorf("exhaust mechanical limit is invalid")
	}
	return &Controller{state: state, limit: limit}, nil
}

func (c *Controller) Balance(ctx context.Context, result model.ControlResult) (ActuatorState, error) {
	select {
	case <-ctx.Done():
		return ActuatorState{}, ctx.Err()
	default:
	}
	return c.state.Apply(result.ZoneID, result.ZoneID+":exhaust", result.ExhaustPercent, c.limit)
}

func (c *Controller) Equipment() []model.EquipmentStatus {
	states := c.state.All()
	result := make([]model.EquipmentStatus, 0, len(states))
	for _, state := range states {
		result = append(result, state.Equipment)
	}
	return result
}
