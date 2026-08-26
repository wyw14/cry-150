package airlock

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type ZoneDoorUpdater interface {
	SetDoor(string, string, string, model.DoorPosition) error
}

type Coordinator struct {
	executor *SerialExecutor
	updater  ZoneDoorUpdater
	mu       sync.Mutex
	active   map[string]string
	now      func() time.Time
}

func NewCoordinator(executor *SerialExecutor, updater ZoneDoorUpdater, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{executor: executor, updater: updater, active: make(map[string]string), now: now}
}

func (c *Coordinator) Begin(zoneID, airlockID, sessionID string) error {
	if zoneID == "" || airlockID == "" || sessionID == "" {
		return fmt.Errorf("airlock session identity is incomplete")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key := zoneID + ":" + airlockID
	if current := c.active[key]; current != "" && current != sessionID {
		return fmt.Errorf("airlock %s is in use by session %s", airlockID, current)
	}
	c.active[key] = sessionID
	return nil
}

func (c *Coordinator) Move(ctx context.Context, zoneID, roomID, side, doorID, sessionID string, target model.DoorPosition) (DoorResult, error) {
	if err := c.Begin(zoneID, roomID, sessionID); err != nil {
		return DoorResult{}, err
	}
	command := DoorCommand{DoorID: doorID, Target: target, SessionID: sessionID, IssuedAt: c.now().UTC()}
	result := c.executor.Submit(ctx, command)
	if result.Err != nil {
		return result, WrapDoorFailure(doorID, sessionID, result.Err)
	}
	if c.updater != nil {
		if err := c.updater.SetDoor(zoneID, roomID, side, result.Position); err != nil {
			return result, fmt.Errorf("apply door %s state: %w", doorID, err)
		}
	}
	return result, nil
}

func (c *Coordinator) End(zoneID, airlockID, sessionID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	key := zoneID + ":" + airlockID
	current := c.active[key]
	if current == "" {
		return nil
	}
	if current != sessionID {
		return fmt.Errorf("airlock %s belongs to session %s", airlockID, current)
	}
	delete(c.active, key)
	return nil
}

func WrapDoorFailure(doorID, sessionID string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("door %s session %s failed: %v", doorID, sessionID, err)
}

func RetryableDoorFailure(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}
