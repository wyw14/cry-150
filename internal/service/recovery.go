package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/zone"
)

type RecoveryResult struct {
	Restored bool   `json:"restored"`
	Revision string `json:"revision"`
	Zones    int    `json:"zones"`
}

func (r *Runtime) RecoverOrInitialize(ctx context.Context) (RecoveryResult, error) {
	envelope, err := r.ZoneRecovery.Restore()
	if err == nil {
		topology, decodeErr := zone.DecodeTopology(strings.NewReader(DefaultTopologyJSON()))
		if decodeErr != nil {
			return RecoveryResult{}, decodeErr
		}
		for _, config := range topology.Zones {
			if bindErr := r.Zones.SetPrerequisites(config.ID, config.Prerequisites); bindErr != nil {
				return RecoveryResult{}, bindErr
			}
			if buildErr := r.buildCascade(config.ID); buildErr != nil {
				return RecoveryResult{}, buildErr
			}
		}
		for _, zoneID := range r.Zones.IDs() {
			if err := r.Permits.RegisterZone(zoneID); err != nil {
				return RecoveryResult{}, err
			}
			if err := r.Pressure.SyncZone(zoneID); err != nil {
				return RecoveryResult{}, err
			}
			if _, err := r.seedZone(ctx, zoneID); err != nil {
				return RecoveryResult{}, err
			}
			if _, err := r.Permits.Evaluate(zoneID); err != nil {
				return RecoveryResult{}, err
			}
			if err := r.ConfirmAirlockRecovery(zoneID); err != nil {
				return RecoveryResult{}, err
			}
		}
		if err := r.SensorRecovery.Connected("gateway-main", r.now()); err != nil {
			return RecoveryResult{}, err
		}
		if err := r.SensorCoordinator.RunAttempts(ctx, 1); err != nil {
			return RecoveryResult{}, err
		}
		if err := r.SensorRecovery.Disconnected("gateway-main", nil, r.now()); err != nil {
			return RecoveryResult{}, err
		}
		return RecoveryResult{Restored: true, Revision: envelope.Revision, Zones: len(envelope.Zones)}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return RecoveryResult{}, fmt.Errorf("restore runtime: %w", err)
	}
	if err := r.Initialize(ctx); err != nil {
		return RecoveryResult{}, err
	}
	return RecoveryResult{Restored: false, Revision: uuid.NewString(), Zones: len(r.Zones.IDs())}, nil
}

func (r *Runtime) SaveCheckpoint() (RecoveryResult, error) {
	revision := uuid.NewString()
	envelope, err := r.ZoneRecovery.Save(revision)
	if err != nil {
		return RecoveryResult{}, err
	}
	return RecoveryResult{Restored: true, Revision: envelope.Revision, Zones: len(envelope.Zones)}, nil
}

func (r *Runtime) ConfirmAirlockRecovery(zoneID string) error {
	snapshot, ok := r.Zones.Get(zoneID)
	if !ok {
		return fmt.Errorf("zone %s is unknown", zoneID)
	}
	doors := make([]string, 0, len(snapshot.Rooms)*2)
	for _, room := range snapshot.Rooms {
		doors = append(doors, room.ID+":inner", room.ID+":outer")
		r.DoorExecutor.Position(room.ID + ":inner")
		r.DoorExecutor.Position(room.ID + ":outer")
	}
	r.AirlockRecovery.Capture()
	return r.AirlockRecovery.ConfirmClosed(doors...)
}
