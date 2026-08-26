package zone

import (
	"fmt"
	"math"

	"github.com/wyw14/cry-150/internal/model"
)

type PressureUpdate struct {
	RoomID         string
	PressurePa     float64
	SupplyPercent  float64
	ExhaustPercent float64
	FilterLoad     float64
}

func ApplyPressure(state *State, zoneID string, update PressureUpdate) (model.ZoneSnapshot, error) {
	if math.IsNaN(update.PressurePa) || math.IsInf(update.PressurePa, 0) {
		return model.ZoneSnapshot{}, fmt.Errorf("room %s pressure is not finite", update.RoomID)
	}
	snapshot, ok := state.Get(zoneID)
	if !ok {
		return model.ZoneSnapshot{}, fmt.Errorf("zone %s is unknown", zoneID)
	}
	room, ok := snapshot.Rooms[update.RoomID]
	if !ok {
		return model.ZoneSnapshot{}, fmt.Errorf("room %s is unknown in zone %s", update.RoomID, zoneID)
	}
	room.PressurePa = update.PressurePa
	room.SupplyPercent = clampPercent(update.SupplyPercent)
	room.ExhaustPercent = clampPercent(update.ExhaustPercent)
	room.FilterLoad = clampPercent(update.FilterLoad)
	return state.SetRoom(zoneID, room)
}

func ApplyDoor(state *State, zoneID, roomID, side string, position model.DoorPosition) (model.ZoneSnapshot, error) {
	snapshot, ok := state.Get(zoneID)
	if !ok {
		return model.ZoneSnapshot{}, fmt.Errorf("zone %s is unknown", zoneID)
	}
	room, ok := snapshot.Rooms[roomID]
	if !ok {
		return model.ZoneSnapshot{}, fmt.Errorf("room %s is unknown", roomID)
	}
	switch side {
	case "inner":
		room.InnerDoor = position
	case "outer":
		room.OuterDoor = position
	default:
		return model.ZoneSnapshot{}, fmt.Errorf("door side %s is invalid", side)
	}
	return state.SetRoom(zoneID, room)
}

func clampPercent(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}
