package airlock

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type DoorDriver interface {
	Move(context.Context, string, model.DoorPosition) error
}

type DoorCommand struct {
	DoorID    string
	Target    model.DoorPosition
	SessionID string
	IssuedAt  time.Time
}

type DoorResult struct {
	Command   DoorCommand
	Position  model.DoorPosition
	Completed time.Time
	Err       error
}

type doorJob struct {
	command DoorCommand
	result  chan DoorResult
}

type SerialExecutor struct {
	ctx    context.Context
	driver DoorDriver
	mu     sync.Mutex
	queues map[string]chan doorJob
	states map[string]model.DoorPosition
	now    func() time.Time
	wg     sync.WaitGroup
}

func NewSerialExecutor(ctx context.Context, driver DoorDriver, now func() time.Time) (*SerialExecutor, error) {
	if ctx == nil || driver == nil {
		return nil, fmt.Errorf("executor context and driver are required")
	}
	if now == nil {
		now = time.Now
	}
	return &SerialExecutor{
		ctx:    ctx,
		driver: driver,
		queues: make(map[string]chan doorJob),
		states: make(map[string]model.DoorPosition),
		now:    now,
	}, nil
}

func (e *SerialExecutor) Submit(ctx context.Context, command DoorCommand) DoorResult {
	if command.DoorID == "" || command.SessionID == "" {
		return DoorResult{Command: command, Err: fmt.Errorf("door command identity is incomplete")}
	}
	queue := e.queue(command.DoorID)
	job := doorJob{command: command, result: make(chan DoorResult, 1)}
	select {
	case queue <- job:
	case <-ctx.Done():
		return DoorResult{Command: command, Err: ctx.Err(), Completed: e.now().UTC()}
	case <-e.ctx.Done():
		return DoorResult{Command: command, Err: e.ctx.Err(), Completed: e.now().UTC()}
	}
	return <-job.result
}

func (e *SerialExecutor) Position(doorID string) model.DoorPosition {
	e.mu.Lock()
	defer e.mu.Unlock()
	position := e.states[doorID]
	if position == "" {
		position = model.DoorClosed
		e.states[doorID] = position
	}
	return position
}

func (e *SerialExecutor) Snapshot() map[string]model.DoorPosition {
	e.mu.Lock()
	defer e.mu.Unlock()
	result := make(map[string]model.DoorPosition, len(e.states))
	for id, position := range e.states {
		result[id] = position
	}
	return result
}

func (e *SerialExecutor) Wait() {
	e.wg.Wait()
}

func (e *SerialExecutor) queue(doorID string) chan doorJob {
	e.mu.Lock()
	defer e.mu.Unlock()
	if queue, ok := e.queues[doorID]; ok {
		return queue
	}
	queue := make(chan doorJob, 16)
	e.queues[doorID] = queue
	e.states[doorID] = model.DoorClosed
	e.wg.Add(1)
	go e.runDoor(doorID, queue)
	return queue
}

func (e *SerialExecutor) runDoor(doorID string, queue <-chan doorJob) {
	defer e.wg.Done()
	for {
		select {
		case <-e.ctx.Done():
			return
		case job := <-queue:
			e.mu.Lock()
			if job.command.Target == model.DoorOpen {
				e.states[doorID] = model.DoorOpening
			} else {
				e.states[doorID] = model.DoorClosing
			}
			e.mu.Unlock()
			err := e.driver.Move(e.ctx, doorID, job.command.Target)
			e.mu.Lock()
			if err != nil {
				e.states[doorID] = model.DoorFault
			} else {
				e.states[doorID] = job.command.Target
			}
			position := e.states[doorID]
			e.mu.Unlock()
			job.result <- DoorResult{Command: job.command, Position: position, Completed: e.now().UTC(), Err: err}
		}
	}
}
