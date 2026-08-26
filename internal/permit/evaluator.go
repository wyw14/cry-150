package permit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
)

type Evaluator struct {
	state *State
	now   func() time.Time
}

func NewEvaluator(state *State, now func() time.Time) *Evaluator {
	if now == nil {
		now = time.Now
	}
	return &Evaluator{state: state, now: now}
}

func (e *Evaluator) Evaluate(zone model.ZoneSnapshot, conditions []string) (model.PermitDecision, error) {
	if zone.ID == "" || zone.SessionID == "" || zone.Generation == 0 {
		return model.PermitDecision{}, fmt.Errorf("zone permit identity is incomplete")
	}
	if len(conditions) == 0 {
		return model.PermitDecision{}, fmt.Errorf("permit conditions are empty")
	}
	copyConditions := make([]string, len(conditions))
	copy(copyConditions, conditions)
	sort.Strings(copyConditions)
	failed := make([]string, 0)
	for _, condition := range copyConditions {
		if strings.Contains(condition, ":open") || strings.Contains(condition, ":fault") || strings.Contains(condition, ":blocked") {
			failed = append(failed, condition)
		}
	}
	digest := sha256.Sum256([]byte(strings.Join(copyConditions, "\n")))
	decision := model.PermitDecision{
		ID: uuid.NewString(), ZoneID: zone.ID, SessionID: zone.SessionID, Generation: zone.Generation,
		Allowed: len(failed) == 0, Prerequisites: copyConditions, Failed: failed,
		EvaluatedAt: e.now().UTC(), EvidenceDigest: hex.EncodeToString(digest[:]),
	}
	if err := e.state.Publish(decision); err != nil {
		return model.PermitDecision{}, err
	}
	return decision, nil
}

func (e *Evaluator) Revoke(zoneID, reason string) (model.PermitDecision, error) {
	current, ok := e.state.Current(zoneID)
	if !ok {
		return model.PermitDecision{}, fmt.Errorf("zone %s has no permit to revoke", zoneID)
	}
	current.ID = uuid.NewString()
	current.Allowed = false
	current.Failed = append(current.Failed, "revoked:"+reason)
	current.EvaluatedAt = e.now().UTC()
	if err := e.state.Publish(current); err != nil {
		return model.PermitDecision{}, err
	}
	return current, nil
}
