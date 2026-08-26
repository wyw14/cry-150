package filter

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

// TestRunAlertsClosesOnceWithConcurrentProducers reproduces the panic
// "close of closed channel" that occurred when a filter differential
// overlimit coincided with a probe disconnect: both producers used to
// defer close(alerts), so the second finisher panicked. The alerts stream
// must be closed exactly once after all producers exit.
func TestRunAlertsClosesOnceWithConcurrentProducers(t *testing.T) {
	state, err := NewState(10, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	coord := NewCoordinator(NewMonitor(state, time.Now), time.Now)

	// Hold both producers until they are both running, then release them
	// together so their exits (and, under the bug, their closes) overlap.
	release := make(chan struct{})
	block := func(ctx context.Context, alerts chan<- model.Incident) {
		<-release
	}
	alerts := coord.RunAlerts(context.Background(), block, block)
	close(release)

	got := 0
	for range alerts {
		got++
	}
	if got != 0 {
		t.Fatalf("expected no incidents, got %d", got)
	}
}

// TestRunAlertsClosesOnceAcrossManyProducers runs the close race with more
// producers. Under the broken per-producer close this surfaces as a panic
// crashing the test binary; with the single post-wait close the stream
// terminates cleanly and every producer ran.
func TestRunAlertsClosesOnceAcrossManyProducers(t *testing.T) {
	state, err := NewState(10, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	coord := NewCoordinator(NewMonitor(state, time.Now), time.Now)

	var ran int32
	const n = 16
	sources := make([]FailureSource, 0, n)
	for i := 0; i < n; i++ {
		sources = append(sources, func(ctx context.Context, alerts chan<- model.Incident) {
			atomic.AddInt32(&ran, 1)
		})
	}

	alerts := coord.RunAlerts(context.Background(), sources...)
	for range alerts {
	}
	if got := atomic.LoadInt32(&ran); got != n {
		t.Fatalf("expected %d producers to run, got %d", n, got)
	}
}
