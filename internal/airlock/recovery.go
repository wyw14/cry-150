package airlock

import (
	"fmt"
	"sync"

	"github.com/wyw14/cry-150/internal/model"
)

type Recovery struct {
	mu        sync.Mutex
	executor  *SerialExecutor
	confirmed map[string]model.DoorPosition
}

func NewRecovery(executor *SerialExecutor) *Recovery {
	return &Recovery{executor: executor, confirmed: make(map[string]model.DoorPosition)}
}

func (r *Recovery) Capture() map[string]model.DoorPosition {
	snapshot := r.executor.Snapshot()
	r.mu.Lock()
	r.confirmed = snapshot
	r.mu.Unlock()
	result := make(map[string]model.DoorPosition, len(snapshot))
	for id, position := range snapshot {
		result[id] = position
	}
	return result
}

func (r *Recovery) ConfirmClosed(doorIDs ...string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, doorID := range doorIDs {
		position, ok := r.confirmed[doorID]
		if !ok {
			return fmt.Errorf("door %s has no recovery observation", doorID)
		}
		if position != model.DoorClosed {
			return fmt.Errorf("door %s recovered as %s", doorID, position)
		}
	}
	return nil
}
