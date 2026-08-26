package zone

import (
	"strings"
	"testing"
)

func TestTopologyValidationAcceptsMultipleZones(t *testing.T) {
	input := `{"revision":"r1","zones":[{"id":"a","name":"A","rooms":[{"id":"a1","name":"A1","target_pressure_pa":-10}],"prerequisites":["pressure"]},{"id":"b","name":"B","rooms":[{"id":"b1","name":"B1","target_pressure_pa":-20}],"prerequisites":["pressure"]}]}`
	topology, err := DecodeTopology(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(topology.Zones) != 2 {
		t.Fatalf("expected two zones, got %d", len(topology.Zones))
	}
}

func TestTopologyRejectsTrailingCorruptFragment(t *testing.T) {
	// The first object is valid on its own but only carries part of the lab.
	// A corrupt fragment is appended after it; the loader must refuse to
	// treat the first object as the complete configuration.
	input := `{"revision":"r1","zones":[{"id":"a","name":"A","rooms":[{"id":"a1","name":"A1","target_pressure_pa":-10}],"prerequisites":["pressure"]}]}{"revision":"r1","zones":[{"id":"b","name":"B","rooms":[{"id":"b1"`
	if _, err := DecodeTopology(strings.NewReader(input)); err == nil {
		t.Fatal("expected error when topology has trailing data after the first object")
	}
}

func TestTopologyRejectsTrailingGarbage(t *testing.T) {
	input := `{"revision":"r1","zones":[{"id":"a","name":"A","rooms":[{"id":"a1","name":"A1","target_pressure_pa":-10}],"prerequisites":["pressure"]}]}<<<corrupt>>>`
	if _, err := DecodeTopology(strings.NewReader(input)); err == nil {
		t.Fatal("expected error when topology has trailing garbage after the first object")
	}
}

func TestTopologyRejectsWhitespaceOnlyTrailingObject(t *testing.T) {
	// Even a trailing second JSON object must be rejected: the document
	// must be a single self-contained object, not a stream of objects.
	input := `{"revision":"r1","zones":[{"id":"a","name":"A","rooms":[{"id":"a1","name":"A1","target_pressure_pa":-10}],"prerequisites":["pressure"]}]}` + "\n" + `{"revision":"r2","zones":[{"id":"b","name":"B","rooms":[{"id":"b1","name":"B1","target_pressure_pa":-20}],"prerequisites":["pressure"]}]}`
	if _, err := DecodeTopology(strings.NewReader(input)); err == nil {
		t.Fatal("expected error when a second topology object is appended")
	}
}
