package service

import (
	"sort"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type Status struct {
	Ready                bool                          `json:"ready"`
	StartedAt            time.Time                     `json:"started_at"`
	Zones                map[string]model.ZoneSnapshot `json:"zones"`
	Watchers             int                           `json:"pressure_watchers"`
	SensorCount          int                           `json:"sensor_count"`
	JournalPath          string                        `json:"journal_path"`
	SnapshotPath         string                        `json:"snapshot_path"`
	DataDir              string                        `json:"data_dir"`
	SupportedModes       []model.ZoneMode              `json:"supported_modes"`
	ModeRanks            map[model.ZoneMode]int        `json:"mode_ranks"`
	ClosedZones          int                           `json:"closed_zones"`
	OccupiedZones        int                           `json:"occupied_zones"`
	JournalEvents        int                           `json:"recent_journal_events"`
	LastJournalSequence  uint64                        `json:"last_journal_sequence"`
	ActiveAccessSessions int                           `json:"active_access_sessions"`
	GatewayConnections   int                           `json:"gateway_connections"`
	GatewayObservations  int                           `json:"gateway_observations"`
	PermitCount          int                           `json:"permit_count"`
	IncidentSummary      map[model.Severity]int        `json:"incident_summary"`
	PermitTemplates      map[string][]string           `json:"permit_templates"`
	CascadeChecks        map[string]CascadeCheck       `json:"cascade_checks"`
	ZoneSensorCounts     map[string]int                `json:"zone_sensor_counts"`
}

type CascadeCheck struct {
	Targets    map[string]float64 `json:"targets"`
	Edges      int                `json:"edges"`
	Violations []string           `json:"violations"`
}

func (r *Runtime) Status() Status {
	zones := r.Zones.All()
	modes := model.KnownModes()
	ranks := make(map[model.ZoneMode]int, len(modes))
	for _, mode := range modes {
		ranks[mode] = model.ModeRank(mode)
	}
	closed, occupied := 0, 0
	templates := make(map[string][]string)
	cascadeChecks := make(map[string]CascadeCheck)
	sensorCounts := make(map[string]int)
	lastSequence := uint64(0)
	for zoneID, snapshot := range zones {
		if model.IsClosedMode(snapshot.Mode) {
			closed++
		}
		if model.IsOccupiedMode(snapshot.Mode) {
			occupied++
		}
		templates[zoneID] = r.PermitBuilder.Template(zoneID)
		sensorCounts[zoneID] = len(r.SensorPressure.ZoneSamples(zoneID))
		if sequence := r.Journal.LastSequence(zoneID); sequence > lastSequence {
			lastSequence = sequence
		}
		if cascade := r.Cascades[zoneID]; cascade != nil {
			actual := make(map[string]float64)
			for roomID := range cascade.Targets() {
				if room, ok := r.PressureState.Room(roomID); ok {
					actual[roomID] = room.PressurePa
				}
			}
			cascadeChecks[zoneID] = CascadeCheck{Targets: cascade.Targets(), Edges: len(cascade.Edges()), Violations: cascade.Violations(actual)}
		}
	}
	recent, _ := r.Recorder.Recent("", 20)
	return Status{
		Ready: true, StartedAt: r.now().UTC(), Zones: zones,
		Watchers: r.PressureState.WatcherCount(), SensorCount: r.SensorState.Count(),
		JournalPath: r.Journal.Path(), SnapshotPath: r.Snapshots.Path(), DataDir: r.DataDir(),
		SupportedModes: modes, ModeRanks: ranks, ClosedZones: closed, OccupiedZones: occupied,
		JournalEvents: len(recent), LastJournalSequence: lastSequence,
		ActiveAccessSessions: len(r.AccessState.Active()), GatewayConnections: r.SensorConnector.Count(),
		GatewayObservations: len(r.SensorRecovery.All()), PermitCount: len(r.PermitState.All()),
		IncidentSummary: r.incidents.Summary(), PermitTemplates: templates, CascadeChecks: cascadeChecks, ZoneSensorCounts: sensorCounts,
	}
}

func (r *Runtime) Operations() []model.OperationRecord {
	return r.operations.List()
}

func (r *Runtime) Equipment() []model.EquipmentStatus {
	result := make([]model.EquipmentStatus, 0)
	result = append(result, r.Supply.Equipment()...)
	result = append(result, r.Exhaust.Equipment()...)
	result = append(result, r.FilterMonitor.Equipment()...)
	for _, zoneID := range r.Zones.IDs() {
		result = append(result, r.AirlockInfo.Equipment(zoneID)...)
	}
	sort.Slice(result, func(a, b int) bool {
		if result[a].ZoneID == result[b].ZoneID {
			return result[a].ID < result[b].ID
		}
		return result[a].ZoneID < result[b].ZoneID
	})
	return model.CloneEquipment(result)
}

func (r *Runtime) Interlocks() []model.InterlockStatus {
	result := make([]model.InterlockStatus, 0)
	for _, zoneID := range r.Zones.IDs() {
		items, err := r.Pressure.Interlocks(zoneID)
		if err == nil {
			result = append(result, items...)
		}
		if decision, ok := r.PermitState.Current(zoneID); ok {
			result = append(result, model.InterlockStatus{
				ID: zoneID + ":permit", ZoneID: zoneID, Name: "access permit",
				Satisfied: decision.Allowed, Reason: decision.EvidenceDigest, ObservedAt: decision.EvaluatedAt,
			})
		}
	}
	sort.Slice(result, func(a, b int) bool { return result[a].ID < result[b].ID })
	return model.CloneInterlocks(result)
}

func (r *Runtime) Incidents() []model.Incident {
	return r.incidents.List()
}

func (r *Runtime) AddIncident(incident model.Incident) error {
	r.incidents.Put(incident)
	_, err := r.Recorder.RecordIncident(incident)
	return err
}

func (r *Runtime) ClearIncident(id string) error {
	return r.incidents.Clear(id, r.now())
}

func (r *Runtime) DefaultZoneRoom() (string, string) {
	ids := r.Zones.IDs()
	if len(ids) == 0 {
		return "", ""
	}
	zoneID := ids[0]
	snapshot, _ := r.Zones.Get(zoneID)
	rooms := make([]string, 0, len(snapshot.Rooms))
	for roomID := range snapshot.Rooms {
		rooms = append(rooms, roomID)
	}
	sort.Strings(rooms)
	if len(rooms) == 0 {
		return zoneID, ""
	}
	return zoneID, rooms[0]
}
