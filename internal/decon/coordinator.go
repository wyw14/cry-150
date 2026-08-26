package decon

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

type Coordinator struct {
	state *State
	now   func() time.Time
}

func NewCoordinator(state *State, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{state: state, now: now}
}

func (c *Coordinator) RunMany(ctx context.Context, plans []Plan) map[string]error {
	results := make(map[string]error, len(plans))
	var mu sync.Mutex
	var zones sync.WaitGroup
	zones.Add(len(plans))
	for _, plan := range plans {
		plan := plan
		go func() {
			defer zones.Done()
			err := c.Run(ctx, plan)
			mu.Lock()
			results[plan.ZoneID] = err
			mu.Unlock()
		}()
	}
	zones.Wait()
	return results
}

func (c *Coordinator) Run(ctx context.Context, plan Plan) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	session := NewSession(plan, c.now())
	if err := c.state.Put(session); err != nil {
		return err
	}
	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error { return plan.Prepare(groupCtx, session) })
	group.Go(func() error { return c.waitForContext(groupCtx, plan.Hold) })
	if err := group.Wait(); err != nil {
		_ = c.state.Put(SetPhase(session, PhaseFailed, c.now(), err))
		return fmt.Errorf("prepare zone %s: %w", plan.ZoneID, err)
	}
	session = SetPhase(session, PhaseDosing, c.now(), nil)
	_ = c.state.Put(session)
	if err := plan.Inject(ctx, session); err != nil {
		_ = c.state.Put(SetPhase(session, PhaseFailed, c.now(), err))
		return fmt.Errorf("dose zone %s: %w", plan.ZoneID, err)
	}
	session = SetPhase(session, PhaseHolding, c.now(), nil)
	_ = c.state.Put(session)
	if err := plan.Maintain(ctx, session); err != nil {
		_ = c.state.Put(SetPhase(session, PhaseFailed, c.now(), err))
		return fmt.Errorf("hold zone %s: %w", plan.ZoneID, err)
	}
	session = SetPhase(session, PhaseExhausting, c.now(), nil)
	_ = c.state.Put(session)
	if err := plan.Ventilate(ctx, session); err != nil {
		_ = c.state.Put(SetPhase(session, PhaseFailed, c.now(), err))
		return fmt.Errorf("ventilate zone %s: %w", plan.ZoneID, err)
	}
	return c.state.Put(SetPhase(session, PhaseComplete, c.now(), nil))
}

func (c *Coordinator) waitForContext(ctx context.Context, duration time.Duration) error {
	if duration == 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
