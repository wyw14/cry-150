package journal

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStorePersistsOrderedEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.jsonl")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 3; index++ {
		event, err := NewEvent("zone-a", "session-a", "sample", "test", map[string]int{"index": index}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Append(event); err != nil {
			t.Fatal(err)
		}
	}
	events, err := store.List("zone-a", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Sequence != 2 || events[1].Sequence != 3 {
		t.Fatalf("unexpected event order: %+v", events)
	}
}
