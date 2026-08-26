package access

import (
	"fmt"

	"github.com/wyw14/cry-150/internal/journal"
	"github.com/wyw14/cry-150/internal/model"
)

type Auditor struct {
	recorder *journal.Recorder
}

func NewAuditor(recorder *journal.Recorder) *Auditor {
	return &Auditor{recorder: recorder}
}

func (a *Auditor) Record(result model.AccessResult) error {
	if a.recorder == nil {
		return fmt.Errorf("access auditor has no recorder")
	}
	_, err := a.recorder.RecordAccess(result)
	return err
}

func (a *Auditor) RecordDenied(zoneID, sessionID, requestID string, reason error) error {
	if reason == nil {
		return fmt.Errorf("denial reason is required")
	}
	if a.recorder == nil {
		return fmt.Errorf("access auditor has no recorder")
	}
	_, err := a.recorder.Record(zoneID, sessionID, "access.denied", "access-controller", map[string]string{
		"request_id": requestID,
		"reason":     reason.Error(),
	})
	return err
}
