package airlock

import (
	"context"
	"errors"
	"testing"
)

func TestDoorDeadlineIdentitySurvivesAirlockBoundary(t *testing.T) {
	err := WrapDoorFailure("inner", "session-a", context.DeadlineExceeded)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("deadline identity was lost across airlock boundary: %v", err)
	}
	if !RetryableDoorFailure(err) {
		t.Fatalf("deadline was not classified as retryable: %v", err)
	}
}
