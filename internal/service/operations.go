package service

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/decon"
	"github.com/wyw14/cry-150/internal/filter"
	"github.com/wyw14/cry-150/internal/model"
	"github.com/wyw14/cry-150/internal/sensor"
)

type OperationStore struct {
	mu      sync.RWMutex
	records map[string]model.OperationRecord
}

func NewOperationStore() *OperationStore {
	return &OperationStore{records: make(map[string]model.OperationRecord)}
}

func (s *OperationStore) Put(record model.OperationRecord) {
	s.mu.Lock()
	s.records[record.ID] = record
	s.mu.Unlock()
}

func (s *OperationStore) List() []model.OperationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.OperationRecord, 0, len(s.records))
	for _, record := range s.records {
		result = append(result, record)
	}
	sort.Slice(result, func(a, b int) bool { return result[a].StartedAt.After(result[b].StartedAt) })
	return model.CloneOperations(result)
}

type IncidentStore struct {
	mu        sync.RWMutex
	incidents map[string]model.Incident
}

func NewIncidentStore() *IncidentStore {
	return &IncidentStore{incidents: make(map[string]model.Incident)}
}

func (s *IncidentStore) Put(incident model.Incident) {
	s.mu.Lock()
	s.incidents[incident.ID] = incident
	s.mu.Unlock()
}

func (s *IncidentStore) Clear(id string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	incident, ok := s.incidents[id]
	if !ok {
		return fmt.Errorf("incident %s is unknown", id)
	}
	incident.Active = false
	cleared := now.UTC()
	incident.ClearedAt = &cleared
	s.incidents[id] = incident
	return nil
}

func (s *IncidentStore) List() []model.Incident {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Incident, 0, len(s.incidents))
	for _, incident := range s.incidents {
		result = append(result, incident)
	}
	sort.Slice(result, func(a, b int) bool { return result[a].OccurredAt.After(result[b].OccurredAt) })
	return model.CloneIncidents(result)
}

func (s *IncidentStore) Summary() map[model.Severity]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := map[model.Severity]int{
		model.SeverityInfo: 0, model.SeverityWarning: 0, model.SeverityCritical: 0,
	}
	for _, incident := range s.incidents {
		if incident.Active {
			result[incident.Severity]++
		}
	}
	return result
}

func (r *Runtime) ChangeZoneMode(ctx context.Context, zoneID string, mode model.ZoneMode, actor string) (model.OperationRecord, error) {
	previous, previousOK := r.Zones.Get(zoneID)
	record := model.OperationRecord{
		ID: uuid.NewString(), ZoneID: zoneID, Kind: "zone-mode", State: "running",
		Actor: actor, Message: fmt.Sprintf("change zone mode to %s", mode), Revision: uuid.NewString(), StartedAt: r.now().UTC(),
	}
	r.operations.Put(record)
	var snapshot model.ZoneSnapshot
	var err error
	if mode == model.ZoneSealed {
		snapshot, err = r.Sealer.Seal(ctx, zoneID, actor)
	} else {
		snapshot, err = r.ZoneCoordinator.ChangeMode(ctx, zoneID, mode, actor)
	}
	completed := r.now().UTC()
	record.FinishedAt = &completed
	if err != nil {
		record.State = "failed"
		record.Message = err.Error()
		r.operations.Put(record)
		return record, err
	}
	if mode == model.ZoneSealed {
		if status, ok := r.Sealer.Last(zoneID); !ok || !status.Closed {
			err := fmt.Errorf("zone %s seal verification is unavailable", zoneID)
			record.State = "failed"
			record.Message = err.Error()
			r.operations.Put(record)
			return record, err
		}
	}
	if previousOK && snapshot.Generation != previous.Generation {
		r.AccessControl.Invalidate(zoneID, previous.Generation)
	}
	if err := r.Pressure.SyncZone(zoneID); err != nil {
		return record, err
	}
	if model.IsClosedMode(mode) {
		if _, err := r.PermitEvaluator.Revoke(zoneID, "zone mode "+string(mode)); err != nil {
			return record, err
		}
	} else {
		if _, err := r.Permits.Evaluate(zoneID); err != nil {
			return record, err
		}
	}
	record.State = "complete"
	record.Revision = snapshot.Revision
	r.operations.Put(record)
	_, err = r.Recorder.RecordOperation(record)
	return record, err
}

func (r *Runtime) Admit(ctx context.Context, zoneID, roomID, requestKey string) (model.AccessResult, error) {
	result, err := r.AccessFlow.Admit(ctx, zoneID, roomID, requestKey)
	if err != nil {
		_ = r.AccessAudit.RecordDenied(zoneID, "", requestKey, err)
		return model.AccessResult{}, err
	}
	if err := r.AccessAudit.Record(result); err != nil {
		return model.AccessResult{}, err
	}
	return result, nil
}

func (r *Runtime) RunDecon(ctx context.Context, zoneID string, failDose bool) error {
	plan := decon.Plan{
		ZoneID: zoneID, Dose: 250, Hold: time.Millisecond,
		Prepare: func(stepCtx context.Context, session decon.Session) error {
			_, err := r.Sealer.Verify(stepCtx, session.ZoneID)
			return err
		},
		Inject: func(stepCtx context.Context, session decon.Session) error {
			if failDose {
				return fmt.Errorf("dosing pump rejected command")
			}
			return nil
		},
		Maintain: func(stepCtx context.Context, session decon.Session) error {
			select {
			case <-stepCtx.Done():
				return stepCtx.Err()
			default:
				return nil
			}
		},
		Ventilate: func(stepCtx context.Context, session decon.Session) error {
			_, err := r.DeconExhaust.StartDeconExhaust(stepCtx, session.ZoneID, 70)
			return err
		},
	}
	results := r.Decon.RunMany(ctx, []decon.Plan{plan})
	err := results[zoneID]
	if r.DeconExhaust.Active(zoneID) {
		if stopErr := r.DeconExhaust.StopDeconExhaust(zoneID); err == nil {
			err = stopErr
		}
	}
	return err
}

func (r *Runtime) PollFilterAlerts(ctx context.Context, zoneID, filterID string, online bool, differential float64) error {
	sources := []filter.FailureSource{r.Filters.OverpressureSource(zoneID, filterID, differential)}
	if !online {
		optional := sensor.OptionalFilterReading(false, 0, r.now())
		if _, err := r.Filters.EvaluateOptional(zoneID, filterID, optional); err != nil {
			return err
		}
		sources = append(sources, r.Filters.SensorLossSource(zoneID, filterID+":sensor"))
	}
	for incident := range r.Filters.RunAlerts(ctx, sources...) {
		if err := r.AddIncident(incident); err != nil {
			return err
		}
	}
	return nil
}
