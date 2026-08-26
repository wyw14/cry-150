package access

import (
	"testing"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

func TestAccessIdempotencyCannotCrossZoneGeneration(t *testing.T) {
	coordinator := NewCoordinator(nil, time.Now)
	result := model.AccessResult{
		RequestID: "request-a", ZoneID: "suite-a", SessionID: "session-one",
		Generation: 1, State: "admitted", DoorID: "inner", Completed: time.Now(),
	}
	if err := coordinator.Store(result, "request-a"); err != nil {
		t.Fatal(err)
	}
	if stale, ok := coordinator.Lookup("suite-a", 2, "request-a"); ok {
		t.Fatalf("new zone generation reused stale result: %+v", stale)
	}
}
