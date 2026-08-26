package access

import (
	"context"
	"fmt"
	"time"

	"github.com/wyw14/cry-150/internal/airlock"
	"github.com/wyw14/cry-150/internal/model"
)

type ZoneReader interface {
	Get(string) (model.ZoneSnapshot, bool)
}

type PressureGuard interface {
	AccessReady(string) (model.ZoneSnapshot, error)
}

type Flow struct {
	state       *State
	coordinator *Coordinator
	airlocks    *airlock.Coordinator
	safety      *airlock.Integration
	pressure    PressureGuard
	zones       ZoneReader
}

func NewFlow(state *State, coordinator *Coordinator, airlocks *airlock.Coordinator, safety *airlock.Integration, pressure PressureGuard, zones ZoneReader) *Flow {
	return &Flow{state: state, coordinator: coordinator, airlocks: airlocks, safety: safety, pressure: pressure, zones: zones}
}

func (f *Flow) Admit(ctx context.Context, zoneID, roomID, requestKey string) (model.AccessResult, error) {
	zone, ok := f.zones.Get(zoneID)
	if !ok {
		return model.AccessResult{}, fmt.Errorf("zone %s is unknown", zoneID)
	}
	if cached, ok := f.coordinator.Lookup(zoneID, zone.Generation, requestKey); ok {
		return cached, nil
	}
	if err := f.coordinator.Authorize(zoneID, zone.Generation, requestKey); err != nil {
		return model.AccessResult{}, err
	}
	if _, err := f.pressure.AccessReady(zoneID); err != nil {
		return model.AccessResult{}, err
	}
	session, err := f.state.Begin(zoneID, roomID, zone.Generation)
	if err != nil {
		return model.AccessResult{}, err
	}
	innerDoor := roomID + ":inner"
	outerDoor := roomID + ":outer"
	if err := f.safety.SafeToOpen(innerDoor, outerDoor); err != nil {
		_, _ = f.state.Complete(session.ID, "blocked")
		return model.AccessResult{}, err
	}
	defer f.airlocks.End(zoneID, roomID, session.ID)
	result, moveErr := f.airlocks.Move(ctx, zoneID, roomID, "inner", innerDoor, session.ID, model.DoorOpen)
	_, _ = f.state.Attempt(session.ID, moveErr)
	if moveErr != nil {
		if IsRetryable(moveErr) {
			return f.retry(ctx, session, requestKey, innerDoor)
		}
		_, _ = f.state.Complete(session.ID, "blocked")
		return model.AccessResult{}, moveErr
	}
	completed, err := f.state.Complete(session.ID, "admitted")
	if err != nil {
		return model.AccessResult{}, err
	}
	accessResult := model.AccessResult{
		RequestID:  requestKey,
		ZoneID:     zoneID,
		SessionID:  session.ID,
		Generation: zone.Generation,
		State:      completed.State,
		DoorID:     result.Command.DoorID,
		Message:    "inner door opened after permit evaluation",
		Completed:  completed.CompletedAt,
	}
	if err := f.coordinator.Store(accessResult, requestKey); err != nil {
		return model.AccessResult{}, err
	}
	return accessResult, nil
}

func (f *Flow) retry(ctx context.Context, session Session, requestKey, doorID string) (model.AccessResult, error) {
	retryCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	result, err := f.airlocks.Move(retryCtx, session.ZoneID, session.RoomID, "inner", doorID, session.ID, model.DoorOpen)
	_, _ = f.state.Attempt(session.ID, err)
	if err != nil {
		_, _ = f.state.Complete(session.ID, "blocked")
		return model.AccessResult{}, err
	}
	completed, err := f.state.Complete(session.ID, "admitted")
	if err != nil {
		return model.AccessResult{}, err
	}
	accessResult := model.AccessResult{
		RequestID: requestKey, ZoneID: session.ZoneID, SessionID: session.ID,
		Generation: session.Generation, State: completed.State, DoorID: result.Command.DoorID,
		Message: "inner door opened after one retry", Completed: completed.CompletedAt,
	}
	if err := f.coordinator.Store(accessResult, requestKey); err != nil {
		return model.AccessResult{}, err
	}
	return accessResult, nil
}
