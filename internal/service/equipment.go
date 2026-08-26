package service

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/wyw14/cry-150/internal/model"
	"github.com/wyw14/cry-150/internal/sensor"
	"github.com/wyw14/cry-150/internal/zone"
)

type GatewayConnection struct {
	mu     sync.Mutex
	closed bool
}

func (c *GatewayConnection) Read(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func (c *GatewayConnection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return io.ErrClosedPipe
	}
	c.closed = true
	return nil
}

type GatewayConnector struct {
	mu          sync.Mutex
	connections int
}

func (c *GatewayConnector) Connect(ctx context.Context) (sensor.Connection, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	c.mu.Lock()
	c.connections++
	c.mu.Unlock()
	return &GatewayConnection{}, nil
}

func (c *GatewayConnector) Count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connections
}

type DoorDriver struct {
	mu        sync.RWMutex
	positions map[string]model.DoorPosition
	latency   time.Duration
}

func NewDoorDriver(latency time.Duration) *DoorDriver {
	return &DoorDriver{positions: make(map[string]model.DoorPosition), latency: latency}
}

func (d *DoorDriver) Move(ctx context.Context, doorID string, target model.DoorPosition) error {
	if doorID == "" {
		return fmt.Errorf("door id is empty")
	}
	if target != model.DoorOpen && target != model.DoorClosed {
		return fmt.Errorf("door %s target %s is unsupported", doorID, target)
	}
	if d.latency > 0 {
		timer := time.NewTimer(d.latency)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	d.mu.Lock()
	d.positions[doorID] = target
	d.mu.Unlock()
	return nil
}

func (d *DoorDriver) Position(doorID string) model.DoorPosition {
	d.mu.RLock()
	defer d.mu.RUnlock()
	position := d.positions[doorID]
	if position == "" {
		return model.DoorClosed
	}
	return position
}

type ZoneDoorUpdater struct {
	zones *zone.State
}

func NewZoneDoorUpdater(zones *zone.State) *ZoneDoorUpdater {
	return &ZoneDoorUpdater{zones: zones}
}

func (u *ZoneDoorUpdater) SetDoor(zoneID, roomID, side string, position model.DoorPosition) error {
	_, err := zone.ApplyDoor(u.zones, zoneID, roomID, side, position)
	return err
}
