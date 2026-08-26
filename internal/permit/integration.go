package permit

import (
	"fmt"

	"github.com/wyw14/cry-150/internal/model"
)

type ZoneSource interface {
	Get(string) (model.ZoneSnapshot, bool)
	Prerequisites(string) []string
}

type ConditionSource interface {
	Conditions(model.ZoneSnapshot) []string
}

type Integration struct {
	zones     ZoneSource
	doors     ConditionSource
	builder   *Builder
	evaluator *Evaluator
}

func NewIntegration(zones ZoneSource, doors ConditionSource, builder *Builder, evaluator *Evaluator) *Integration {
	return &Integration{zones: zones, doors: doors, builder: builder, evaluator: evaluator}
}

func (i *Integration) RegisterZone(zoneID string) error {
	prerequisites := i.zones.Prerequisites(zoneID)
	if len(prerequisites) == 0 {
		return fmt.Errorf("zone %s has no configured prerequisites", zoneID)
	}
	return i.builder.Register(zoneID, prerequisites)
}

func (i *Integration) Evaluate(zoneID string) (model.PermitDecision, error) {
	zone, ok := i.zones.Get(zoneID)
	if !ok {
		return model.PermitDecision{}, fmt.Errorf("zone %s is unknown", zoneID)
	}
	dynamic := i.doors.Conditions(zone)
	for _, room := range zone.Rooms {
		if room.FilterLoad >= 90 {
			dynamic = append(dynamic, "filter:"+room.ID+":blocked")
		} else {
			dynamic = append(dynamic, "filter:"+room.ID+":normal")
		}
	}
	conditions, err := i.builder.Build(zoneID, dynamic...)
	if err != nil {
		return model.PermitDecision{}, err
	}
	return i.evaluator.Evaluate(zone, conditions)
}

func (i *Integration) AllowAccess(zoneID string, generation uint64) error {
	return i.evaluator.state.AllowAccess(zoneID, generation)
}
