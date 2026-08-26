package permit

import (
	"sort"
	"strings"
	"testing"
)

func staticPrerequisites() []string {
	return []string{"pressure:stable", "filter:available", "doors:closed"}
}

func dynamicFor(prefix string) []string {
	// Mirrors airlock.Integration.Conditions + filter conditions for a 3-room zone.
	return []string{
		"door:" + prefix + "-airlock:inner:closed",
		"door:" + prefix + "-airlock:outer:closed",
		"door:" + prefix + "-lab:inner:closed",
		"door:" + prefix + "-lab:outer:closed",
		"door:" + prefix + "-decon:inner:closed",
		"door:" + prefix + "-decon:outer:closed",
		"filter:" + prefix + "-airlock:normal",
		"filter:" + prefix + "-lab:normal",
		"filter:" + prefix + "-decon:normal",
	}
}

func sortedClone(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	sort.Strings(out)
	return out
}

// TestBuilderTemplateStaysStatic asserts that dynamic conditions supplied to
// Build never persist into the stored template. The template must remain the
// static prerequisites registered for the zone, otherwise stale door/filter
// conditions leak across evaluations (and, under re-enable order changes,
// across the wrong zone's permit decision).
func TestBuilderTemplateStaysStatic(t *testing.T) {
	builder := NewBuilder()
	if err := builder.Register("suite-a", staticPrerequisites()); err != nil {
		t.Fatal(err)
	}
	if err := builder.Register("suite-b", staticPrerequisites()); err != nil {
		t.Fatal(err)
	}

	// Enable A first, then B: each evaluation feeds the zone's own dynamic
	// conditions through Build, exactly as permit.Integration.Evaluate does.
	if _, err := builder.Build("suite-a", dynamicFor("a")...); err != nil {
		t.Fatal(err)
	}
	if _, err := builder.Build("suite-b", dynamicFor("b")...); err != nil {
		t.Fatal(err)
	}
	// A second enable of B must not accumulate B's previous dynamic conditions.
	if _, err := builder.Build("suite-b", dynamicFor("b")...); err != nil {
		t.Fatal(err)
	}

	want := sortedClone(staticPrerequisites())
	for _, zoneID := range []string{"suite-a", "suite-b"} {
		got := sortedClone(builder.Template(zoneID))
		if !equalSlices(got, want) {
			t.Fatalf("zone %s template was polluted with dynamic conditions:\n got=%v\nwant=%v", zoneID, got, want)
		}
	}
}

// TestBuilderReturnedConditionsContainDynamic confirms Build still returns the
// full condition set (static + dynamic) for evaluation; only the stored
// template must be left untouched.
func TestBuilderReturnedConditionsContainDynamic(t *testing.T) {
	builder := NewBuilder()
	if err := builder.Register("suite-a", staticPrerequisites()); err != nil {
		t.Fatal(err)
	}
	conditions, err := builder.Build("suite-a", dynamicFor("a")...)
	if err != nil {
		t.Fatal(err)
	}
	expected := append(sortedClone(staticPrerequisites()), dynamicFor("a")...)
	sort.Strings(expected)
	if !equalSlices(conditions, expected) {
		t.Fatalf("Build did not return static+dynamic conditions:\n got=%v\nwant=%v", conditions, expected)
	}
	// Re-evaluating must yield the same set, not a growing one.
	again, err := builder.Build("suite-a", dynamicFor("a")...)
	if err != nil {
		t.Fatal(err)
	}
	if !equalSlices(again, conditions) {
		t.Fatalf("Build is not idempotent across evaluations:\n got=%v\nwant=%v", again, conditions)
	}
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestBuilderNoCrossZoneContamination guards against the reported symptom:
// after enabling A then B, B's permit material must not contain A's airlock
// door IDs.
func TestBuilderNoCrossZoneContamination(t *testing.T) {
	builder := NewBuilder()
	if err := builder.Register("suite-a", staticPrerequisites()); err != nil {
		t.Fatal(err)
	}
	if err := builder.Register("suite-b", staticPrerequisites()); err != nil {
		t.Fatal(err)
	}
	if _, err := builder.Build("suite-a", dynamicFor("a")...); err != nil {
		t.Fatal(err)
	}
	bConditions, err := builder.Build("suite-b", dynamicFor("b")...)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range bConditions {
		if strings.Contains(c, "a-") {
			t.Fatalf("zone B permit material contaminated with zone A identifier: %q", c)
		}
	}
}
