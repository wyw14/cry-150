package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

type RecoveryEnvelope struct {
	Revision  string                  `json:"revision"`
	CreatedAt time.Time               `json:"created_at"`
	Zones     map[string]ZoneSnapshot `json:"zones"`
	Checksum  string                  `json:"checksum"`
}

func NewRecoveryEnvelope(revision string, zones map[string]ZoneSnapshot, now time.Time) (RecoveryEnvelope, error) {
	envelope := RecoveryEnvelope{
		Revision:  revision,
		CreatedAt: now.UTC(),
		Zones:     CloneZones(zones),
	}
	checksum, err := envelope.ContentChecksum()
	if err != nil {
		return RecoveryEnvelope{}, err
	}
	envelope.Checksum = checksum
	return envelope, nil
}

func (r RecoveryEnvelope) ContentChecksum() (string, error) {
	payload := struct {
		Revision  string                  `json:"revision"`
		CreatedAt time.Time               `json:"created_at"`
		Zones     map[string]ZoneSnapshot `json:"zones"`
	}{r.Revision, r.CreatedAt, r.Zones}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal recovery envelope: %w", err)
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func (r RecoveryEnvelope) Validate() error {
	if r.Revision == "" {
		return fmt.Errorf("recovery revision is empty")
	}
	if r.CreatedAt.IsZero() {
		return fmt.Errorf("recovery timestamp is empty")
	}
	if len(r.Zones) == 0 {
		return fmt.Errorf("recovery snapshot has no zones")
	}
	checksum, err := r.ContentChecksum()
	if err != nil {
		return err
	}
	if checksum != r.Checksum {
		return fmt.Errorf("recovery checksum mismatch")
	}
	for id, snapshot := range r.Zones {
		if id == "" || snapshot.ID != id {
			return fmt.Errorf("recovery zone identity mismatch for %q", id)
		}
		if snapshot.Generation == 0 || snapshot.SessionID == "" {
			return fmt.Errorf("recovery zone %s has incomplete session", id)
		}
	}
	return nil
}
