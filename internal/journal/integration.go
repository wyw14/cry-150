package journal

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type Recorder struct {
	store *Store
	now   func() time.Time
}

func NewRecorder(store *Store, now func() time.Time) *Recorder {
	if now == nil {
		now = time.Now
	}
	return &Recorder{store: store, now: now}
}

func (r *Recorder) Record(zoneID, sessionID, kind, actor string, payload any) (Event, error) {
	if r.store == nil {
		return Event{}, fmt.Errorf("journal recorder has no store")
	}
	event, err := NewEvent(zoneID, sessionID, kind, actor, payload, r.now())
	if err != nil {
		return Event{}, err
	}
	return r.store.Append(event)
}

func (r *Recorder) RecordOperation(operation model.OperationRecord) (Event, error) {
	return r.Record(operation.ZoneID, operation.Revision, "operation."+operation.Kind, operation.Actor, operation)
}

func (r *Recorder) RecordAccess(result model.AccessResult) (Event, error) {
	return r.Record(result.ZoneID, result.SessionID, "access."+result.State, "access-controller", result)
}

func (r *Recorder) RecordControl(result model.ControlResult) (Event, error) {
	return r.Record(result.ZoneID, result.Revision, "pressure.control", "pressure-controller", result)
}

func (r *Recorder) RecordIncident(incident model.Incident) (Event, error) {
	return r.Record(incident.ZoneID, "", "incident."+string(incident.Severity), incident.Source, incident)
}

func (r *Recorder) Recent(zoneID string, limit int) ([]Event, error) {
	return r.store.List(zoneID, 0, limit)
}
