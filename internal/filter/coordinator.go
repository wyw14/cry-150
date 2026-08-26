package filter

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
	"github.com/wyw14/cry-150/internal/sensor"
)

type FailureSource func(context.Context, chan<- model.Incident)

type Coordinator struct {
	monitor *Monitor
	now     func() time.Time
}

func NewCoordinator(monitor *Monitor, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{monitor: monitor, now: now}
}

func (c *Coordinator) RunAlerts(ctx context.Context, sources ...FailureSource) <-chan model.Incident {
	alerts := make(chan model.Incident, len(sources)*2+1)
	var producers sync.WaitGroup
	producers.Add(len(sources))
	for _, source := range sources {
		source := source
		go func() {
			defer producers.Done()
			source(ctx, alerts)
		}()
	}
	// Close the shared alerts stream exactly once, after every producer has
	// exited. Closing inside each producer would race against the others and
	// panic with "close of closed channel" when multiple sources (e.g. a
	// differential overlimit coinciding with a probe disconnect) finish near
	// simultaneously.
	go func() {
		producers.Wait()
		close(alerts)
	}()
	return alerts
}

func (c *Coordinator) EvaluateOptional(zoneID, filterID string, reading sensor.Measurement) (model.EquipmentStatus, error) {
	if reading == nil {
		return model.EquipmentStatus{
			ID: filterID, ZoneID: zoneID, Kind: "hepa-filter", State: "optional-unconfigured", ObservedAt: c.now().UTC(),
		}, nil
	}
	status, _, err := c.monitor.Observe(context.Background(), zoneID, filterID, reading.Value())
	return status, err
}

func (c *Coordinator) SensorLossSource(zoneID, sensorID string) FailureSource {
	return func(ctx context.Context, alerts chan<- model.Incident) {
		incident := model.Incident{
			ID: uuid.NewString(), ZoneID: zoneID, Severity: model.SeverityCritical,
			Source: sensorID, Message: "filter sensor stream unavailable", Active: true, OccurredAt: c.now().UTC(),
		}
		select {
		case alerts <- incident:
		case <-ctx.Done():
		}
	}
}

func (c *Coordinator) OverpressureSource(zoneID, filterID string, value float64) FailureSource {
	return func(ctx context.Context, alerts chan<- model.Incident) {
		_, incident, err := c.monitor.Observe(ctx, zoneID, filterID, value)
		if err != nil || incident == nil {
			return
		}
		select {
		case alerts <- *incident:
		case <-ctx.Done():
		}
	}
}

func (c *Coordinator) Require(zoneID, filterID string) error {
	status, ok := c.monitor.state.Get(filterID)
	if !ok {
		return fmt.Errorf("required filter %s has no reading", filterID)
	}
	if status.ZoneID != zoneID || status.State != "normal" {
		return fmt.Errorf("filter %s state %s blocks zone %s", filterID, status.State, zoneID)
	}
	return nil
}
