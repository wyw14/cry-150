package sensor

import (
	"fmt"
	"sync"
	"time"
)

type LinkObservation struct {
	GatewayID    string    `json:"gateway_id"`
	ConnectedAt  time.Time `json:"connected_at"`
	Disconnected time.Time `json:"disconnected_at,omitempty"`
	Attempts     int       `json:"attempts"`
	LastError    string    `json:"last_error,omitempty"`
}

type Recovery struct {
	mu    sync.RWMutex
	links map[string]LinkObservation
}

func NewRecovery() *Recovery {
	return &Recovery{links: make(map[string]LinkObservation)}
}

func (r *Recovery) Connected(gatewayID string, now time.Time) error {
	if gatewayID == "" || now.IsZero() {
		return fmt.Errorf("gateway connection identity is incomplete")
	}
	r.mu.Lock()
	observation := r.links[gatewayID]
	observation.GatewayID = gatewayID
	observation.ConnectedAt = now.UTC()
	observation.Disconnected = time.Time{}
	observation.Attempts++
	observation.LastError = ""
	r.links[gatewayID] = observation
	r.mu.Unlock()
	return nil
}

func (r *Recovery) Disconnected(gatewayID string, err error, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	observation, ok := r.links[gatewayID]
	if !ok {
		return fmt.Errorf("gateway %s has no connection observation", gatewayID)
	}
	observation.Disconnected = now.UTC()
	if err != nil {
		observation.LastError = err.Error()
	}
	r.links[gatewayID] = observation
	return nil
}

func (r *Recovery) All() []LinkObservation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]LinkObservation, 0, len(r.links))
	for _, observation := range r.links {
		result = append(result, observation)
	}
	return result
}
