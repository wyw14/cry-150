package model

import "fmt"

var transitions = map[ZoneMode]map[ZoneMode]bool{
	ZoneOccupied: {
		ZoneRestricted: true,
		ZoneEvacuating: true,
	},
	ZoneRestricted: {
		ZoneOccupied:   true,
		ZoneEvacuating: true,
		ZoneSealed:     true,
	},
	ZoneEvacuating: {
		ZoneRestricted: true,
		ZoneSealed:     true,
	},
	ZoneSealed: {
		ZoneDecontaminating: true,
		ZoneRestricted:      true,
	},
	ZoneDecontaminating: {
		ZoneReleased: true,
		ZoneSealed:   true,
	},
	ZoneReleased: {
		ZoneOccupied:   true,
		ZoneRestricted: true,
	},
}

func ValidateTransition(from, to ZoneMode) error {
	if from == to {
		return nil
	}
	allowed, ok := transitions[from]
	if !ok || !allowed[to] {
		return fmt.Errorf("zone transition %s to %s is not allowed", from, to)
	}
	return nil
}

func IsClosedMode(mode ZoneMode) bool {
	return mode == ZoneSealed || mode == ZoneDecontaminating
}

func IsOccupiedMode(mode ZoneMode) bool {
	return mode == ZoneOccupied || mode == ZoneRestricted
}

func ModeRank(mode ZoneMode) int {
	switch mode {
	case ZoneOccupied:
		return 1
	case ZoneRestricted:
		return 2
	case ZoneEvacuating:
		return 3
	case ZoneSealed:
		return 4
	case ZoneDecontaminating:
		return 5
	case ZoneReleased:
		return 6
	default:
		return 0
	}
}

func KnownModes() []ZoneMode {
	return []ZoneMode{
		ZoneOccupied,
		ZoneRestricted,
		ZoneEvacuating,
		ZoneSealed,
		ZoneDecontaminating,
		ZoneReleased,
	}
}
