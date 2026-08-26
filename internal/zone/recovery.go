package zone

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-150/internal/journal"
	"github.com/wyw14/cry-150/internal/model"
)

type Recovery struct {
	state     *State
	snapshots *journal.SnapshotStore
	now       func() time.Time
}

func NewRecovery(state *State, snapshots *journal.SnapshotStore, now func() time.Time) *Recovery {
	if now == nil {
		now = time.Now
	}
	return &Recovery{state: state, snapshots: snapshots, now: now}
}

func (r *Recovery) Save(revision string) (model.RecoveryEnvelope, error) {
	if r.snapshots == nil {
		return model.RecoveryEnvelope{}, fmt.Errorf("snapshot store is unavailable")
	}
	envelope, err := model.NewRecoveryEnvelope(revision, r.state.All(), r.now())
	if err != nil {
		return model.RecoveryEnvelope{}, err
	}
	if err := r.snapshots.Save(envelope); err != nil {
		return model.RecoveryEnvelope{}, err
	}
	return envelope, nil
}

func (r *Recovery) Restore() (model.RecoveryEnvelope, error) {
	if r.snapshots == nil {
		return model.RecoveryEnvelope{}, fmt.Errorf("snapshot store is unavailable")
	}
	envelope, err := r.snapshots.Load()
	if err != nil {
		return model.RecoveryEnvelope{}, err
	}
	if err := r.state.Restore(envelope.Zones); err != nil {
		return model.RecoveryEnvelope{}, err
	}
	return envelope, nil
}
