package model

import (
	"testing"
	"time"
)

func TestZoneLifecycleAcceptsOperationalSequence(t *testing.T) {
	sequence := []ZoneMode{ZoneRestricted, ZoneEvacuating, ZoneSealed, ZoneDecontaminating, ZoneReleased, ZoneOccupied}
	for index := 0; index+1 < len(sequence); index++ {
		if err := ValidateTransition(sequence[index], sequence[index+1]); err != nil {
			t.Fatalf("transition %s to %s: %v", sequence[index], sequence[index+1], err)
		}
	}
}

func TestRecoveryEnvelopeDetectsMutation(t *testing.T) {
	zone := ZoneSnapshot{ID: "z", SessionID: "s", Generation: 1, Mode: ZoneRestricted, Rooms: map[string]RoomSnapshot{"r": {ID: "r"}}}
	envelope, err := NewRecoveryEnvelope("rev", map[string]ZoneSnapshot{"z": zone}, testTime())
	if err != nil {
		t.Fatal(err)
	}
	if err := envelope.Validate(); err != nil {
		t.Fatal(err)
	}
	envelope.Zones["z"] = ZoneSnapshot{ID: "z", SessionID: "other", Generation: 1, Rooms: map[string]RoomSnapshot{"r": {ID: "r"}}}
	if err := envelope.Validate(); err == nil {
		t.Fatal("mutated envelope passed validation")
	}
}

func testTime() time.Time {
	return time.Date(2026, 8, 27, 0, 0, 0, 0, time.UTC)
}
