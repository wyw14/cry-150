package sensor

import (
	"context"
	"fmt"

	"github.com/wyw14/cry-150/internal/model"
)

type PressureSink interface {
	Update(model.RoomSnapshot)
}

type Integration struct {
	state    *State
	receiver *Receiver
	pressure PressureSink
}

func NewIntegration(state *State, receiver *Receiver, pressure PressureSink) *Integration {
	return &Integration{state: state, receiver: receiver, pressure: pressure}
}

func (i *Integration) PublishPressure(ctx context.Context, room model.RoomSnapshot, sample model.SensorSample) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if sample.Kind != "pressure" || sample.SensorID == "" {
		return fmt.Errorf("sample %s is not a pressure sample", sample.ID)
	}
	if err := i.receiver.Accept(ctx, sample); err != nil {
		return err
	}
	room.PressurePa = sample.Value
	if i.pressure != nil {
		i.pressure.Update(room)
	}
	return nil
}

func (i *Integration) FilterReading(sensorID string) Measurement {
	sample, ok := i.state.Latest(sensorID)
	if !ok {
		return nil
	}
	reading, err := NewReading(sample.Value, sample.Observed, sample.SensorID)
	if err != nil {
		return nil
	}
	return reading
}

func (i *Integration) ZoneSamples(zoneID string) []model.SensorSample {
	return i.state.Zone(zoneID)
}
