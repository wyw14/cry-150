package api

import (
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

func TestStatusCachePublishesOnlyFullyBuiltZoneMap(t *testing.T) {
	cache := NewStatusCache()
	zones := map[string]model.ZoneSnapshot{
		"suite-a": {ID: "suite-a", SessionID: "a", Generation: 1, Rooms: map[string]model.RoomSnapshot{"a": {ID: "a"}}},
		"suite-b": {ID: "suite-b", SessionID: "b", Generation: 1, Rooms: map[string]model.RoomSnapshot{"b": {ID: "b"}}},
	}
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	var once sync.Once
	go func() {
		cache.Publish(zones, func(zoneID string) {
			once.Do(func() {
				close(started)
				<-release
			})
		})
		close(done)
	}()
	<-started
	visible := cache.Snapshot()
	close(release)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("status publish did not finish")
	}
	if len(visible.Zones) != 0 {
		t.Fatalf("reader observed an in-progress status map with %d zones", len(visible.Zones))
	}
	if final := cache.Snapshot(); len(final.Zones) != 2 {
		t.Fatalf("final snapshot has %d zones", len(final.Zones))
	}
}
