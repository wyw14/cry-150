package pressure

import "testing"

func TestCascadeReportsUnsafeGradient(t *testing.T) {
	cascade, err := NewCascade(map[string]float64{"corridor": 0, "lab": -15}, []Edge{{From: "corridor", To: "lab", MinimumPa: 10}})
	if err != nil {
		t.Fatal(err)
	}
	if violations := cascade.Violations(map[string]float64{"corridor": 0, "lab": -12}); len(violations) != 0 {
		t.Fatalf("unexpected violations: %v", violations)
	}
	if violations := cascade.Violations(map[string]float64{"corridor": -8, "lab": -12}); len(violations) != 1 {
		t.Fatalf("expected one violation, got %v", violations)
	}
}
