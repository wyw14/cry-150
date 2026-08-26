package zone

import (
	"strings"
	"testing"
)

func TestZoneTopologyLoaderRejectsTrailingCorruption(t *testing.T) {
	valid := `{"revision":"r1","zones":[{"id":"suite-a","name":"Suite A","rooms":[{"id":"lab-a","name":"Lab A","target_pressure_pa":-18}],"prerequisites":["pressure"]}]}`
	input := valid + "\n{\"damaged\":"
	if _, err := DecodeTopology(strings.NewReader(input)); err == nil {
		t.Fatal("loader accepted content after the complete topology object")
	}
}
