package zone

import (
	"strings"
	"testing"
)

// TestTopologyAcceptsCleanSingleObject is the positive control for the
// trailing-data guard: a single, well-formed topology document (no trailing
// bytes) must still decode and validate successfully, so the guard does not
// over-reject valid input.
func TestTopologyAcceptsCleanSingleObject(t *testing.T) {
	input := `{"revision":"r1","zones":[{"id":"a","name":"A","rooms":[{"id":"a1","name":"A1","target_pressure_pa":-10}],"prerequisites":["pressure"]},{"id":"b","name":"B","rooms":[{"id":"b1","name":"B1","target_pressure_pa":-20}],"prerequisites":["pressure"]}]}`
	topology, err := DecodeTopology(strings.NewReader(input))
	if err != nil {
		t.Fatalf("expected clean single-object topology to decode, got %v", err)
	}
	if len(topology.Zones) != 2 {
		t.Fatalf("expected two zones, got %d", len(topology.Zones))
	}
	if topology.Revision != "r1" {
		t.Fatalf("expected revision r1, got %q", topology.Revision)
	}
}
