package api

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-150/internal/pressure"
)

func TestPressureWatcherStopsWhenClientDisconnects(t *testing.T) {
	root, stopRoot := context.WithCancel(context.Background())
	state := pressure.NewState()
	coordinator := NewCoordinator(NewStatusCache(), state, root)
	request, disconnect := context.WithCancel(context.Background())
	if _, err := coordinator.OpenPressureWatch(request); err != nil {
		t.Fatal(err)
	}
	if state.WatcherCount() != 1 {
		t.Fatalf("expected one watcher, got %d", state.WatcherCount())
	}
	disconnect()
	deadline := time.Now().Add(300 * time.Millisecond)
	for state.WatcherCount() != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	remaining := state.WatcherCount()
	stopRoot()
	if remaining != 0 {
		t.Fatalf("request watcher survived client disconnect: %d", remaining)
	}
}
