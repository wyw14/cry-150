package airlock

import (
	"fmt"
	"sort"

	"github.com/wyw14/cry-150/internal/model"
)

type Integration struct {
	executor *SerialExecutor
}

func NewIntegration(executor *SerialExecutor) *Integration {
	return &Integration{executor: executor}
}

func (i *Integration) Conditions(zone model.ZoneSnapshot) []string {
	conditions := make([]string, 0, len(zone.Rooms)*2)
	for _, room := range zone.Rooms {
		conditions = append(conditions,
			fmt.Sprintf("door:%s:inner:%s", room.ID, room.InnerDoor),
			fmt.Sprintf("door:%s:outer:%s", room.ID, room.OuterDoor),
		)
	}
	sort.Strings(conditions)
	return conditions
}

func (i *Integration) SafeToOpen(innerDoorID, outerDoorID string) error {
	inner := i.executor.Position(innerDoorID)
	outer := i.executor.Position(outerDoorID)
	if inner != model.DoorClosed && outer != model.DoorClosed {
		return fmt.Errorf("airlock doors %s and %s are not both safe", innerDoorID, outerDoorID)
	}
	if inner == model.DoorFault || outer == model.DoorFault {
		return fmt.Errorf("airlock contains a faulted door")
	}
	return nil
}

func (i *Integration) Equipment(zoneID string) []model.EquipmentStatus {
	snapshot := i.executor.Snapshot()
	result := make([]model.EquipmentStatus, 0, len(snapshot))
	for id, position := range snapshot {
		result = append(result, model.EquipmentStatus{ID: id, ZoneID: zoneID, Kind: "door", State: string(position)})
	}
	sort.Slice(result, func(a, b int) bool { return result[a].ID < result[b].ID })
	return result
}
