package service

import (
	"context"
	"strings"
	"testing"

	"github.com/wyw14/cry-150/internal/model"
)

// TestRuntimePermitTemplateStaysStaticAcrossEnable reproduces the reported
// fault: enabling suite A then suite B caused B's permit material to inherit
// stale airlock door IDs from A, and restarting with a reversed enable order
// moved the contamination to the other zone. The root cause was
// permit.Builder.Build writing dynamic conditions back into the stored template;
// the fix keeps the template immutable. This test exercises the real runtime
// path (ChangeZoneMode -> Permits.Evaluate -> Builder.Build) and asserts both
// zones' permit templates remain the static prerequisites regardless of enable
// order.
func TestRuntimePermitTemplateStaysStaticAcrossEnable(t *testing.T) {
	t.Run("enable A then B", func(t *testing.T) {
		rt := newPermitTestRuntime(t)
		defer rt.Close()

		mustEnableZone(t, rt, "suite-a")
		mustEnableZone(t, rt, "suite-b")

		assertTemplatesStatic(t, rt)
	})

	t.Run("enable B then A (reversed order)", func(t *testing.T) {
		rt := newPermitTestRuntime(t)
		defer rt.Close()

		mustEnableZone(t, rt, "suite-b")
		mustEnableZone(t, rt, "suite-a")

		assertTemplatesStatic(t, rt)
	})
}

// TestRuntimePermitDecisionFreeOfOtherZoneDoors asserts the concrete symptom:
// after enabling both zones, neither permit decision carries the other zone's
// airlock door IDs in its prerequisites.
func TestRuntimePermitDecisionFreeOfOtherZoneDoors(t *testing.T) {
	rt := newPermitTestRuntime(t)
	defer rt.Close()

	mustEnableZone(t, rt, "suite-a")
	mustEnableZone(t, rt, "suite-b")

	checks := []struct {
		zoneID      string
		forbidden   string
		ownRoom     string
	}{
		{"suite-a", "b-", "a-airlock"},
		{"suite-b", "a-", "b-airlock"},
	}
	for _, c := range checks {
		decision, ok := rt.PermitState.Current(c.zoneID)
		if !ok {
			t.Fatalf("zone %s has no permit decision", c.zoneID)
		}
		for _, cond := range decision.Prerequisites {
			if strings.Contains(cond, c.forbidden) {
				t.Fatalf("zone %s permit decision contaminated with foreign door ID %q", c.zoneID, cond)
			}
		}
		// Sanity: the zone's own room must be present, so an empty decision is
		// not mistaken for "clean".
		if !prereqContains(decision.Prerequisites, c.ownRoom) {
			t.Fatalf("zone %s permit decision missing its own room %s: %v", c.zoneID, c.ownRoom, decision.Prerequisites)
		}
	}
}

func newPermitTestRuntime(t *testing.T) *Runtime {
	t.Helper()
	rt, err := NewRuntime(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Initialize(context.Background()); err != nil {
		t.Fatal(err)
	}
	return rt
}

// mustEnableZone transitions a zone to ZoneOccupied (an "enable" operation),
// which routes through Runtime.ChangeZoneMode and re-evaluates the permit,
// exercising Builder.Build with that zone's current dynamic door conditions.
func mustEnableZone(t *testing.T, rt *Runtime, zoneID string) {
	t.Helper()
	if _, err := rt.ChangeZoneMode(context.Background(), zoneID, model.ZoneOccupied, "tester"); err != nil {
		t.Fatalf("enable zone %s: %v", zoneID, err)
	}
}

func assertTemplatesStatic(t *testing.T, rt *Runtime) {
	t.Helper()
	for _, zoneID := range []string{"suite-a", "suite-b"} {
		template := rt.PermitBuilder.Template(zoneID)
		if len(template) != 3 {
			t.Fatalf("zone %s permit template should hold only static prerequisites, got %v", zoneID, template)
		}
		// The configured prerequisites are pressure:stable, filter:available,
		// doors:closed. Any door:<room> or filter:<room>:... entry would mean a
		// dynamic condition leaked into the immutable template.
		for _, cond := range template {
			if strings.HasPrefix(cond, "door:") {
				t.Fatalf("zone %s permit template leaked dynamic door condition %q", zoneID, cond)
			}
			if strings.HasPrefix(cond, "filter:") && strings.Contains(cond, ":") && !strings.HasSuffix(cond, ":available") && !strings.HasSuffix(cond, ":normal") {
				// "filter:available" is a static prerequisite; reject dynamic
				// room-scoped filter conditions like "filter:<room>:normal".
				parts := strings.SplitN(cond, ":", 2)
				if len(parts) > 1 && strings.Contains(parts[1], ":") {
					t.Fatalf("zone %s permit template leaked dynamic filter condition %q", zoneID, cond)
				}
			}
		}
	}
}

func prereqContains(prereqs []string, needle string) bool {
	for _, p := range prereqs {
		if strings.Contains(p, needle) {
			return true
		}
	}
	return false
}
