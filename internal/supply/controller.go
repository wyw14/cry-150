package supply

import (
	"context"
	"fmt"

	"github.com/wyw14/cry-150/internal/model"
)

type Controller struct {
	state *State
}

func NewController(state *State) *Controller {
	return &Controller{state: state}
}

func (c *Controller) Balance(ctx context.Context, result model.ControlResult) (model.EquipmentStatus, error) {
	select {
	case <-ctx.Done():
		return model.EquipmentStatus{}, ctx.Err()
	default:
	}
	if result.ZoneID == "" {
		return model.EquipmentStatus{}, fmt.Errorf("control result has no zone")
	}
	return c.state.Apply(result.ZoneID, result.ZoneID+":supply", result.SupplyPercent)
}

func (c *Controller) Shutdown(zoneID string) (model.EquipmentStatus, error) {
	return c.state.Stop(zoneID + ":supply")
}

func (c *Controller) Equipment() []model.EquipmentStatus {
	return c.state.All()
}
