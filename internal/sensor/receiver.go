package sensor

import (
	"context"
	"fmt"
	"sync"

	"github.com/wyw14/cry-150/internal/model"
)

type Receiver struct {
	state     *State
	mu        sync.Mutex
	sequences map[string]uint64
}

func NewReceiver(state *State) *Receiver {
	return &Receiver{state: state, sequences: make(map[string]uint64)}
}

func (r *Receiver) Accept(ctx context.Context, sample model.SensorSample) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	r.mu.Lock()
	expected := r.sequences[sample.SensorID] + 1
	if sample.Sequence != expected {
		r.mu.Unlock()
		return fmt.Errorf("sensor %s expected sequence %d, got %d", sample.SensorID, expected, sample.Sequence)
	}
	r.sequences[sample.SensorID] = sample.Sequence
	r.mu.Unlock()
	if err := r.state.Add(sample); err != nil {
		r.mu.Lock()
		r.sequences[sample.SensorID]--
		r.mu.Unlock()
		return err
	}
	return nil
}
