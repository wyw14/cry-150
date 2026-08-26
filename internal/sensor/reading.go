package sensor

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
)

type Measurement interface {
	Value() float64
	ObservedAt() time.Time
	Source() string
}

type Reading struct {
	value      float64
	observedAt time.Time
	source     string
}

func NewReading(value float64, observedAt time.Time, source string) (*Reading, error) {
	if observedAt.IsZero() || source == "" {
		return nil, fmt.Errorf("reading metadata is incomplete")
	}
	return &Reading{value: value, observedAt: observedAt.UTC(), source: source}, nil
}

func (r *Reading) Value() float64 {
	return r.value
}

func (r *Reading) ObservedAt() time.Time {
	return r.observedAt
}

func (r *Reading) Source() string {
	return r.source
}

func OptionalFilterReading(configured bool, value float64, now time.Time) Measurement {
	if !configured {
		var reading *Reading
		return reading
	}
	reading, err := NewReading(value, now, "filter-differential")
	if err != nil {
		return nil
	}
	return reading
}

func ToSample(zoneID, sensorID, kind, unit, gatewayID string, sequence uint64, reading Measurement) (model.SensorSample, error) {
	if reading == nil {
		return model.SensorSample{}, fmt.Errorf("measurement is absent")
	}
	if zoneID == "" || sensorID == "" || sequence == 0 {
		return model.SensorSample{}, fmt.Errorf("sample identity is incomplete")
	}
	return model.SensorSample{
		ID:        uuid.NewString(),
		ZoneID:    zoneID,
		SensorID:  sensorID,
		Kind:      kind,
		Value:     reading.Value(),
		Unit:      unit,
		Quality:   "good",
		Observed:  reading.ObservedAt(),
		Sequence:  sequence,
		GatewayID: gatewayID,
	}, nil
}
