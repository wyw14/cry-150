package service

import (
	"context"
	"testing"
)

func TestRuntimeInitializesOperationalViews(t *testing.T) {
	runtime, err := NewRuntime(context.Background(), t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.Initialize(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(runtime.Zones.IDs()) != 2 {
		t.Fatalf("expected two zones, got %d", len(runtime.Zones.IDs()))
	}
	if len(runtime.Equipment()) == 0 || len(runtime.Interlocks()) == 0 {
		t.Fatal("runtime views were not populated")
	}
	if err := runtime.Close(); err != nil {
		t.Fatal(err)
	}
}
