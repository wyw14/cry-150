package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry-150/internal/access"
	"github.com/wyw14/cry-150/internal/airlock"
	"github.com/wyw14/cry-150/internal/decon"
	"github.com/wyw14/cry-150/internal/exhaust"
	"github.com/wyw14/cry-150/internal/filter"
	"github.com/wyw14/cry-150/internal/journal"
	"github.com/wyw14/cry-150/internal/model"
	"github.com/wyw14/cry-150/internal/permit"
	"github.com/wyw14/cry-150/internal/pressure"
	"github.com/wyw14/cry-150/internal/sensor"
	"github.com/wyw14/cry-150/internal/supply"
	"github.com/wyw14/cry-150/internal/zone"
)

type Runtime struct {
	ctx               context.Context
	cancel            context.CancelFunc
	now               func() time.Time
	dataDir           string
	Journal           *journal.Store
	Recorder          *journal.Recorder
	Snapshots         *journal.SnapshotStore
	Zones             *zone.State
	ZoneCoordinator   *zone.Coordinator
	Sealer            *zone.Sealer
	ZoneRecovery      *zone.Recovery
	PressureState     *pressure.State
	PressureControl   *pressure.Controller
	PressureGuard     *pressure.Guard
	Pressure          *pressure.Integration
	DoorDriver        *DoorDriver
	DoorExecutor      *airlock.SerialExecutor
	Airlocks          *airlock.Coordinator
	AirlockInfo       *airlock.Integration
	AirlockRecovery   *airlock.Recovery
	AccessState       *access.State
	AccessControl     *access.Coordinator
	AccessFlow        *access.Flow
	AccessAudit       *access.Auditor
	SupplyState       *supply.State
	Supply            *supply.Controller
	SupplyProfile     supply.Profile
	ExhaustState      *exhaust.State
	Exhaust           *exhaust.Controller
	DeconExhaust      *exhaust.Integration
	FilterState       *filter.State
	FilterMonitor     *filter.Monitor
	Filters           *filter.Coordinator
	SensorState       *sensor.State
	SensorReceiver    *sensor.Receiver
	SensorPressure    *sensor.Integration
	SensorRecovery    *sensor.Recovery
	SensorConnector   *GatewayConnector
	SensorCoordinator *sensor.Coordinator
	PermitState       *permit.State
	PermitBuilder     *permit.Builder
	PermitEvaluator   *permit.Evaluator
	Permits           *permit.Integration
	DeconState        *decon.State
	Decon             *decon.Coordinator
	Cascades          map[string]*pressure.Cascade
	incidents         *IncidentStore
	operations        *OperationStore
}

func NewRuntime(parent context.Context, dataDir string, now func() time.Time) (*Runtime, error) {
	if parent == nil {
		parent = context.Background()
	}
	if now == nil {
		now = time.Now
	}
	if strings.TrimSpace(dataDir) == "" {
		return nil, fmt.Errorf("runtime data directory is empty")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create runtime data directory: %w", err)
	}
	ctx, cancel := context.WithCancel(parent)
	store, err := journal.Open(filepath.Join(dataDir, "events.jsonl"))
	if err != nil {
		cancel()
		return nil, err
	}
	recorder := journal.NewRecorder(store, now)
	snapshots := journal.NewSnapshotStore(filepath.Join(dataDir, "zones.snapshot.json"))
	zones := zone.NewState(now)
	zoneCoordinator := zone.NewCoordinator(zones, recorder, now)
	sealer := zone.NewSealer(zones, now)
	zoneRecovery := zone.NewRecovery(zones, snapshots, now)
	pressureState := pressure.NewState()
	pressureController, err := pressure.NewController(pressure.ControllerConfig{
		Proportional: 0.8, Integral: 0.08, Minimum: 10, Maximum: 90, IntegralMin: -30, IntegralMax: 30,
	}, now)
	if err != nil {
		cancel()
		return nil, err
	}
	pressureGuard, err := pressure.NewGuard(4)
	if err != nil {
		cancel()
		return nil, err
	}
	pressureIntegration := pressure.NewIntegration(zones, pressureState, pressureGuard)
	doorDriver := NewDoorDriver(2 * time.Millisecond)
	doorExecutor, err := airlock.NewSerialExecutor(ctx, doorDriver, now)
	if err != nil {
		cancel()
		return nil, err
	}
	airlocks := airlock.NewCoordinator(doorExecutor, NewZoneDoorUpdater(zones), now)
	airlockInfo := airlock.NewIntegration(doorExecutor)
	airlockRecovery := airlock.NewRecovery(doorExecutor)
	permitState := permit.NewState()
	permitBuilder := permit.NewBuilder()
	permitEvaluator := permit.NewEvaluator(permitState, now)
	permits := permit.NewIntegration(zones, airlockInfo, permitBuilder, permitEvaluator)
	accessState := access.NewState(now)
	accessControl := access.NewCoordinator(permits, now)
	accessFlow := access.NewFlow(accessState, accessControl, airlocks, airlockInfo, pressureIntegration, zones)
	accessAudit := access.NewAuditor(recorder)
	supplyState := supply.NewState(now)
	supplyController := supply.NewController(supplyState)
	supplyProfile := supply.DefaultProfile()
	if err := supplyProfile.Validate(); err != nil {
		cancel()
		return nil, err
	}
	exhaustState := exhaust.NewState(now)
	exhaustController, err := exhaust.NewController(exhaustState, 88)
	if err != nil {
		cancel()
		return nil, err
	}
	filterState, err := filter.NewState(80, now)
	if err != nil {
		cancel()
		return nil, err
	}
	filterMonitor := filter.NewMonitor(filterState, now)
	filterCoordinator := filter.NewCoordinator(filterMonitor, now)
	sensorState := sensor.NewState(64)
	sensorReceiver := sensor.NewReceiver(sensorState)
	sensorConnector := &GatewayConnector{}
	sensorCoordinator, err := sensor.NewCoordinator(sensorConnector, time.Millisecond, now)
	if err != nil {
		cancel()
		return nil, err
	}
	runtime := &Runtime{
		ctx: ctx, cancel: cancel, now: now, dataDir: dataDir,
		Journal: store, Recorder: recorder, Snapshots: snapshots,
		Zones: zones, ZoneCoordinator: zoneCoordinator, Sealer: sealer, ZoneRecovery: zoneRecovery,
		PressureState: pressureState, PressureControl: pressureController, PressureGuard: pressureGuard, Pressure: pressureIntegration,
		DoorDriver: doorDriver, DoorExecutor: doorExecutor, Airlocks: airlocks, AirlockInfo: airlockInfo, AirlockRecovery: airlockRecovery,
		AccessState: accessState, AccessControl: accessControl, AccessFlow: accessFlow, AccessAudit: accessAudit,
		SupplyState: supplyState, Supply: supplyController, SupplyProfile: supplyProfile,
		ExhaustState: exhaustState, Exhaust: exhaustController, DeconExhaust: exhaust.NewIntegration(exhaustController),
		FilterState: filterState, FilterMonitor: filterMonitor, Filters: filterCoordinator,
		SensorState: sensorState, SensorReceiver: sensorReceiver,
		SensorPressure: sensor.NewIntegration(sensorState, sensorReceiver, pressureState), SensorRecovery: sensor.NewRecovery(),
		SensorConnector: sensorConnector, SensorCoordinator: sensorCoordinator,
		PermitState: permitState, PermitBuilder: permitBuilder, PermitEvaluator: permitEvaluator, Permits: permits,
		DeconState: decon.NewState(), Cascades: make(map[string]*pressure.Cascade), incidents: NewIncidentStore(), operations: NewOperationStore(),
	}
	runtime.Decon = decon.NewCoordinator(runtime.DeconState, now)
	return runtime, nil
}

func (r *Runtime) Initialize(ctx context.Context) error {
	topology, err := zone.DecodeTopology(strings.NewReader(DefaultTopologyJSON()))
	if err != nil {
		return err
	}
	if err := r.ZoneCoordinator.ApplyTopology(ctx, topology); err != nil {
		return err
	}
	for _, zoneID := range r.Zones.IDs() {
		if err := r.buildCascade(zoneID); err != nil {
			return err
		}
		if err := r.Permits.RegisterZone(zoneID); err != nil {
			return err
		}
		if err := r.Pressure.SyncZone(zoneID); err != nil {
			return err
		}
		if _, err := r.seedZone(ctx, zoneID); err != nil {
			return err
		}
		if _, err := r.Permits.Evaluate(zoneID); err != nil {
			return err
		}
		if err := r.ConfirmAirlockRecovery(zoneID); err != nil {
			return err
		}
	}
	if err := r.SensorRecovery.Connected("gateway-main", r.now()); err != nil {
		return err
	}
	if err := r.SensorCoordinator.RunAttempts(ctx, 1); err != nil {
		return err
	}
	if err := r.SensorRecovery.Disconnected("gateway-main", nil, r.now()); err != nil {
		return err
	}
	_, err = r.ZoneRecovery.Save(topology.Revision)
	return err
}

func (r *Runtime) seedZone(ctx context.Context, zoneID string) (model.ControlResult, error) {
	snapshot, ok := r.Zones.Get(zoneID)
	if !ok {
		return model.ControlResult{}, fmt.Errorf("zone %s is unknown", zoneID)
	}
	for _, room := range snapshot.Rooms {
		reading, err := sensor.NewReading(room.PressurePa, r.now(), room.ID+":pressure")
		if err != nil {
			return model.ControlResult{}, err
		}
		sample, err := sensor.ToSample(zoneID, room.ID+":pressure", "pressure", "Pa", "gateway-main", 1, reading)
		if err != nil {
			return model.ControlResult{}, err
		}
		if _, err := zone.ApplyPressure(r.Zones, zoneID, zone.PressureUpdate{
			RoomID: room.ID, PressurePa: sample.Value, SupplyPercent: room.SupplyPercent,
			ExhaustPercent: room.ExhaustPercent, FilterLoad: room.FilterLoad,
		}); err != nil {
			return model.ControlResult{}, err
		}
		if err := r.SensorPressure.PublishPressure(ctx, room, sample); err != nil {
			return model.ControlResult{}, err
		}
		filterReading, err := sensor.NewReading(room.FilterLoad, r.now(), room.ID+":filter")
		if err != nil {
			return model.ControlResult{}, err
		}
		filterSample, err := sensor.ToSample(zoneID, room.ID+":filter", "filter", "Pa", "gateway-main", 1, filterReading)
		if err != nil {
			return model.ControlResult{}, err
		}
		if err := r.SensorReceiver.Accept(ctx, filterSample); err != nil {
			return model.ControlResult{}, err
		}
		filterMeasurement := r.SensorPressure.FilterReading(room.ID + ":filter")
		_, err = r.Filters.EvaluateOptional(zoneID, room.ID+":filter", filterMeasurement)
		if err != nil {
			return model.ControlResult{}, err
		}
		if err := r.Filters.Require(zoneID, room.ID+":filter"); err != nil {
			return model.ControlResult{}, err
		}
		if len(r.SensorState.History(room.ID+":pressure")) == 0 {
			return model.ControlResult{}, fmt.Errorf("room %s pressure history was not retained", room.ID)
		}
	}
	if err := r.PollFilterAlerts(ctx, zoneID, zoneID+":filter", true, 12); err != nil {
		return model.ControlResult{}, err
	}
	r.PressureControl.Reset(50)
	result := r.PressureControl.Step(zoneID, -18, -18, 50, 1)
	result = r.PressureControl.Last()
	result.SupplyPercent = r.SupplyProfile.Clamp(50, result.SupplyPercent, 1)
	if _, err := r.Supply.Balance(ctx, result); err != nil {
		return model.ControlResult{}, err
	}
	if _, err := r.Exhaust.Balance(ctx, result); err != nil {
		return model.ControlResult{}, err
	}
	if _, err := r.Recorder.RecordControl(result); err != nil {
		return model.ControlResult{}, err
	}
	return result, nil
}

func (r *Runtime) Close() error {
	r.cancel()
	r.DoorExecutor.Wait()
	_, err := r.SaveCheckpoint()
	return err
}

func (r *Runtime) Context() context.Context {
	return r.ctx
}

func (r *Runtime) DataDir() string {
	return r.dataDir
}

func (r *Runtime) buildCascade(zoneID string) error {
	snapshot, ok := r.Zones.Get(zoneID)
	if !ok {
		return fmt.Errorf("zone %s is unknown", zoneID)
	}
	rooms := make([]model.RoomSnapshot, 0, len(snapshot.Rooms))
	for _, room := range snapshot.Rooms {
		rooms = append(rooms, room)
	}
	sort.Slice(rooms, func(a, b int) bool { return rooms[a].TargetPressurePa > rooms[b].TargetPressurePa })
	targets := make(map[string]float64, len(rooms))
	edges := make([]pressure.Edge, 0, len(rooms)-1)
	for index, room := range rooms {
		targets[room.ID] = room.TargetPressurePa
		if index > 0 {
			edges = append(edges, pressure.Edge{From: rooms[index-1].ID, To: room.ID, MinimumPa: 5})
		}
	}
	cascade, err := pressure.NewCascade(targets, edges)
	if err != nil {
		return err
	}
	r.Cascades[zoneID] = cascade
	return nil
}
