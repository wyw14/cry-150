package api

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
	"github.com/wyw14/cry-150/internal/pressure"
)

type StatusSnapshot struct {
	Revision string                        `json:"revision"`
	Zones    map[string]model.ZoneSnapshot `json:"zones"`
}

type StatusCache struct {
	current atomic.Pointer[StatusSnapshot]
}

func NewStatusCache() *StatusCache {
	cache := &StatusCache{}
	cache.current.Store(&StatusSnapshot{Revision: uuid.NewString(), Zones: make(map[string]model.ZoneSnapshot)})
	return cache
}

func (c *StatusCache) Publish(zones map[string]model.ZoneSnapshot, afterRoom func(string)) StatusSnapshot {
	next := &StatusSnapshot{Revision: uuid.NewString(), Zones: make(map[string]model.ZoneSnapshot, len(zones))}
	for id, zone := range zones {
		next.Zones[id] = model.CloneZone(zone)
		if afterRoom != nil {
			afterRoom(id)
		}
	}
	c.current.Store(next)
	return cloneStatus(*next)
}

func (c *StatusCache) Snapshot() StatusSnapshot {
	current := c.current.Load()
	if current == nil {
		return StatusSnapshot{Zones: make(map[string]model.ZoneSnapshot)}
	}
	return cloneStatus(*current)
}

func cloneStatus(source StatusSnapshot) StatusSnapshot {
	return StatusSnapshot{Revision: source.Revision, Zones: model.CloneZones(source.Zones)}
}

type Coordinator struct {
	cache       *StatusCache
	pressure    *pressure.State
	serviceRoot context.Context
}

func NewCoordinator(cache *StatusCache, pressureState *pressure.State, serviceRoot context.Context) *Coordinator {
	return &Coordinator{cache: cache, pressure: pressureState, serviceRoot: serviceRoot}
}

func (c *Coordinator) Refresh(zones map[string]model.ZoneSnapshot) StatusSnapshot {
	return c.cache.Publish(zones, nil)
}

func (c *Coordinator) OpenPressureWatch(requestContext context.Context) (<-chan model.RoomSnapshot, error) {
	if requestContext == nil {
		return nil, fmt.Errorf("pressure watch request context is nil")
	}
	return c.pressure.Watch(requestContext, 16)
}

func (c *Coordinator) Cache() StatusSnapshot {
	return c.cache.Snapshot()
}
