package journal

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID        string          `json:"id"`
	Sequence  uint64          `json:"sequence"`
	ZoneID    string          `json:"zone_id"`
	SessionID string          `json:"session_id"`
	Kind      string          `json:"kind"`
	Actor     string          `json:"actor"`
	Occurred  time.Time       `json:"occurred_at"`
	Payload   json.RawMessage `json:"payload"`
}

func NewEvent(zoneID, sessionID, kind, actor string, payload any, now time.Time) (Event, error) {
	if zoneID == "" || kind == "" {
		return Event{}, fmt.Errorf("event zone and kind are required")
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Event{}, fmt.Errorf("marshal event payload: %w", err)
	}
	return Event{
		ID:        uuid.NewString(),
		ZoneID:    zoneID,
		SessionID: sessionID,
		Kind:      kind,
		Actor:     actor,
		Occurred:  now.UTC(),
		Payload:   encoded,
	}, nil
}

func (e Event) Validate() error {
	if _, err := uuid.Parse(e.ID); err != nil {
		return fmt.Errorf("event id: %w", err)
	}
	if e.Sequence == 0 {
		return fmt.Errorf("event sequence is zero")
	}
	if e.ZoneID == "" || e.Kind == "" || e.Occurred.IsZero() {
		return fmt.Errorf("event metadata is incomplete")
	}
	if !json.Valid(e.Payload) {
		return fmt.Errorf("event payload is invalid json")
	}
	return nil
}
