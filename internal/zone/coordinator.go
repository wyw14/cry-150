package zone

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/wyw14/cry-150/internal/journal"
	"github.com/wyw14/cry-150/internal/model"
)

type RoomConfig struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	TargetPressurePa float64 `json:"target_pressure_pa"`
}

type ZoneConfig struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	Rooms         []RoomConfig `json:"rooms"`
	Prerequisites []string     `json:"prerequisites"`
}

type Topology struct {
	Revision string       `json:"revision"`
	Zones    []ZoneConfig `json:"zones"`
}

type Coordinator struct {
	state    *State
	recorder *journal.Recorder
	now      func() time.Time
}

func NewCoordinator(state *State, recorder *journal.Recorder, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{state: state, recorder: recorder, now: now}
}

func DecodeTopology(reader io.Reader) (Topology, error) {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	var topology Topology
	if err := decoder.Decode(&topology); err != nil {
		return Topology{}, fmt.Errorf("decode zone topology: %w", err)
	}
	// A topology document must be a single, self-contained JSON object.
	// json.Decoder.Decode reads exactly one top-level value and stops, so
	// without this check a corrupted fragment appended after the first
	// object would be silently dropped and the first object (which may hold
	// only part of the lab, e.g. a single suite) would be treated as the
	// complete configuration while the service still reports ready.
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		return Topology{}, fmt.Errorf("zone topology must be a single object: trailing data after top-level value")
	}
	if err := topology.Validate(); err != nil {
		return Topology{}, err
	}
	return topology, nil
}

func (t Topology) Validate() error {
	if strings.TrimSpace(t.Revision) == "" {
		return fmt.Errorf("topology revision is empty")
	}
	if len(t.Zones) == 0 {
		return fmt.Errorf("topology has no zones")
	}
	seenZones := make(map[string]bool)
	seenRooms := make(map[string]bool)
	for _, zone := range t.Zones {
		if zone.ID == "" || zone.Name == "" {
			return fmt.Errorf("topology contains an unnamed zone")
		}
		if seenZones[zone.ID] {
			return fmt.Errorf("topology contains duplicate zone %s", zone.ID)
		}
		seenZones[zone.ID] = true
		if len(zone.Rooms) == 0 {
			return fmt.Errorf("zone %s has no rooms", zone.ID)
		}
		for _, room := range zone.Rooms {
			if room.ID == "" || room.Name == "" {
				return fmt.Errorf("zone %s contains an unnamed room", zone.ID)
			}
			if seenRooms[room.ID] {
				return fmt.Errorf("topology contains duplicate room %s", room.ID)
			}
			seenRooms[room.ID] = true
		}
	}
	return nil
}

func (c *Coordinator) ApplyTopology(ctx context.Context, topology Topology) error {
	if err := topology.Validate(); err != nil {
		return err
	}
	for _, config := range topology.Zones {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		rooms := make([]model.RoomSnapshot, 0, len(config.Rooms))
		for _, room := range config.Rooms {
			rooms = append(rooms, model.RoomSnapshot{
				ID:               room.ID,
				Name:             room.Name,
				TargetPressurePa: room.TargetPressurePa,
				PressurePa:       room.TargetPressurePa,
				SupplyPercent:    50,
				ExhaustPercent:   50,
				FilterLoad:       12,
				InnerDoor:        model.DoorClosed,
				OuterDoor:        model.DoorClosed,
			})
		}
		snapshot, err := c.state.Register(config.ID, config.Name, rooms, config.Prerequisites)
		if err != nil {
			return err
		}
		if c.recorder != nil {
			_, err = c.recorder.Record(config.ID, snapshot.SessionID, "zone.registered", "topology-loader", snapshot)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Coordinator) ChangeMode(ctx context.Context, zoneID string, target model.ZoneMode, actor string) (model.ZoneSnapshot, error) {
	select {
	case <-ctx.Done():
		return model.ZoneSnapshot{}, ctx.Err()
	default:
	}
	snapshot, err := c.state.Transition(zoneID, target)
	if err != nil {
		return model.ZoneSnapshot{}, err
	}
	if c.recorder != nil {
		_, err = c.recorder.Record(zoneID, snapshot.SessionID, "zone.mode.changed", actor, map[string]any{
			"mode":       target,
			"generation": snapshot.Generation,
			"revision":   snapshot.Revision,
			"changed_at": c.now().UTC(),
		})
	}
	return snapshot, err
}
