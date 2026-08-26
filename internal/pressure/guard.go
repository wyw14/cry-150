package pressure

import (
	"fmt"
	"math"

	"github.com/wyw14/cry-150/internal/model"
)

type Guard struct {
	tolerance float64
}

func NewGuard(tolerance float64) (*Guard, error) {
	if tolerance <= 0 {
		return nil, fmt.Errorf("pressure tolerance must be positive")
	}
	return &Guard{tolerance: tolerance}, nil
}

func (g *Guard) Check(snapshot model.ZoneSnapshot) error {
	if snapshot.Mode == model.ZoneEvacuating || snapshot.Mode == model.ZoneDecontaminating {
		return fmt.Errorf("zone %s mode %s blocks access", snapshot.ID, snapshot.Mode)
	}
	for _, room := range snapshot.Rooms {
		if math.Abs(room.PressurePa-room.TargetPressurePa) > g.tolerance {
			return fmt.Errorf("room %s pressure %.2fPa is outside target %.2fPa", room.ID, room.PressurePa, room.TargetPressurePa)
		}
		if room.FilterLoad >= 90 {
			return fmt.Errorf("room %s filter load is %.1f percent", room.ID, room.FilterLoad)
		}
	}
	return nil
}

func (g *Guard) Interlocks(snapshot model.ZoneSnapshot) []model.InterlockStatus {
	result := make([]model.InterlockStatus, 0, len(snapshot.Rooms))
	for _, room := range snapshot.Rooms {
		delta := math.Abs(room.PressurePa - room.TargetPressurePa)
		result = append(result, model.InterlockStatus{
			ID:         snapshot.ID + ":pressure:" + room.ID,
			ZoneID:     snapshot.ID,
			Name:       room.Name + " pressure",
			Satisfied:  delta <= g.tolerance,
			Reason:     fmt.Sprintf("delta %.2fPa, tolerance %.2fPa", delta, g.tolerance),
			ObservedAt: snapshot.UpdatedAt,
		})
	}
	return result
}
