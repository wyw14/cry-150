package supply

import "fmt"

type Profile struct {
	Name            string  `json:"name"`
	OccupiedFloor   float64 `json:"occupied_floor"`
	RestrictedFloor float64 `json:"restricted_floor"`
	DeconFloor      float64 `json:"decon_floor"`
	RampPerSecond   float64 `json:"ramp_per_second"`
}

func DefaultProfile() Profile {
	return Profile{Name: "biosafety-default", OccupiedFloor: 45, RestrictedFloor: 35, DeconFloor: 20, RampPerSecond: 8}
}

func (p Profile) Validate() error {
	if p.Name == "" {
		return fmt.Errorf("supply profile name is empty")
	}
	if p.OccupiedFloor < 0 || p.OccupiedFloor > 100 || p.RestrictedFloor < 0 || p.RestrictedFloor > 100 || p.DeconFloor < 0 || p.DeconFloor > 100 {
		return fmt.Errorf("supply profile floor is outside range")
	}
	if p.RampPerSecond <= 0 {
		return fmt.Errorf("supply profile ramp must be positive")
	}
	return nil
}

func (p Profile) Clamp(current, requested, elapsedSeconds float64) float64 {
	maximumDelta := p.RampPerSecond * elapsedSeconds
	if requested > current+maximumDelta {
		return current + maximumDelta
	}
	if requested < current-maximumDelta {
		return current - maximumDelta
	}
	return requested
}
