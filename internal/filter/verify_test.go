package filter

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
)

func TestConcurrentFilterFailuresDoNotDoubleCloseAlertStream(t *testing.T) {
	state, err := NewState(80, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	coordinator := NewCoordinator(NewMonitor(state, time.Now), time.Now)
	source := func(name string) FailureSource {
		return func(ctx context.Context, alerts chan<- model.Incident) {
			alerts <- model.Incident{ID: uuid.NewString(), ZoneID: "suite-a", Source: name, Active: true, OccurredAt: time.Now()}
		}
	}
	count := 0
	for range coordinator.RunAlerts(context.Background(), source("pressure"), source("sensor")) {
		count++
	}
	if count != 2 {
		t.Fatalf("expected both failure records, got %d", count)
	}
}
