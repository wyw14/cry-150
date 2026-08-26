package filter

import (
	"testing"
	"time"

	"github.com/wyw14/cry-150/internal/sensor"
)

func TestMissingOptionalFilterReadingDoesNotBecomeCallableInterface(t *testing.T) {
	state, err := NewState(80, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	coordinator := NewCoordinator(NewMonitor(state, time.Now), time.Now)
	reading := sensor.OptionalFilterReading(false, 0, time.Now())
	status, err := coordinator.EvaluateOptional("suite-a", "backup-filter", reading)
	if err != nil {
		t.Fatal(err)
	}
	if status.State != "optional-unconfigured" {
		t.Fatalf("unexpected optional filter state: %s", status.State)
	}
}
