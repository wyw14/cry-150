package decon

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Step func(context.Context, Session) error

type Plan struct {
	ZoneID    string
	Dose      float64
	Hold      time.Duration
	Prepare   Step
	Inject    Step
	Maintain  Step
	Ventilate Step
}

func (p Plan) Validate() error {
	if p.ZoneID == "" || p.Dose <= 0 || p.Hold < 0 {
		return fmt.Errorf("decon plan metadata is invalid")
	}
	if p.Prepare == nil || p.Inject == nil || p.Maintain == nil || p.Ventilate == nil {
		return fmt.Errorf("decon plan has an incomplete step chain")
	}
	return nil
}

func NewSession(plan Plan, now time.Time) Session {
	return Session{ID: uuid.NewString(), ZoneID: plan.ZoneID, Phase: PhasePreparing, Dose: plan.Dose, StartedAt: now.UTC(), UpdatedAt: now.UTC()}
}

func SetPhase(session Session, phase Phase, now time.Time, err error) Session {
	session.Phase = phase
	session.UpdatedAt = now.UTC()
	if err != nil {
		session.LastError = err.Error()
	}
	return session
}
