package model

import "time"

type ZoneMode string

const (
	ZoneOccupied        ZoneMode = "occupied"
	ZoneRestricted      ZoneMode = "restricted"
	ZoneEvacuating      ZoneMode = "evacuating"
	ZoneSealed          ZoneMode = "sealed"
	ZoneDecontaminating ZoneMode = "decontaminating"
	ZoneReleased        ZoneMode = "released"
)

type DoorPosition string

const (
	DoorClosed  DoorPosition = "closed"
	DoorOpening DoorPosition = "opening"
	DoorOpen    DoorPosition = "open"
	DoorClosing DoorPosition = "closing"
	DoorFault   DoorPosition = "fault"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type SensorSample struct {
	ID        string    `json:"id"`
	ZoneID    string    `json:"zone_id"`
	SensorID  string    `json:"sensor_id"`
	Kind      string    `json:"kind"`
	Value     float64   `json:"value"`
	Unit      string    `json:"unit"`
	Quality   string    `json:"quality"`
	Observed  time.Time `json:"observed_at"`
	Sequence  uint64    `json:"sequence"`
	GatewayID string    `json:"gateway_id"`
}

type RoomSnapshot struct {
	ID               string       `json:"id"`
	Name             string       `json:"name"`
	PressurePa       float64      `json:"pressure_pa"`
	TargetPressurePa float64      `json:"target_pressure_pa"`
	SupplyPercent    float64      `json:"supply_percent"`
	ExhaustPercent   float64      `json:"exhaust_percent"`
	FilterLoad       float64      `json:"filter_load"`
	InnerDoor        DoorPosition `json:"inner_door"`
	OuterDoor        DoorPosition `json:"outer_door"`
}

type ZoneSnapshot struct {
	ID         string                  `json:"id"`
	Name       string                  `json:"name"`
	Mode       ZoneMode                `json:"mode"`
	SessionID  string                  `json:"session_id"`
	Generation uint64                  `json:"generation"`
	Revision   string                  `json:"revision"`
	Rooms      map[string]RoomSnapshot `json:"rooms"`
	UpdatedAt  time.Time               `json:"updated_at"`
}

type OperationRecord struct {
	ID         string     `json:"id"`
	ZoneID     string     `json:"zone_id"`
	Kind       string     `json:"kind"`
	State      string     `json:"state"`
	Actor      string     `json:"actor"`
	Message    string     `json:"message"`
	Revision   string     `json:"revision"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

type EquipmentStatus struct {
	ID         string    `json:"id"`
	ZoneID     string    `json:"zone_id"`
	Kind       string    `json:"kind"`
	State      string    `json:"state"`
	Output     float64   `json:"output"`
	Limit      float64   `json:"limit"`
	ObservedAt time.Time `json:"observed_at"`
}

type InterlockStatus struct {
	ID         string    `json:"id"`
	ZoneID     string    `json:"zone_id"`
	Name       string    `json:"name"`
	Satisfied  bool      `json:"satisfied"`
	Reason     string    `json:"reason"`
	ObservedAt time.Time `json:"observed_at"`
}

type Incident struct {
	ID         string     `json:"id"`
	ZoneID     string     `json:"zone_id"`
	Severity   Severity   `json:"severity"`
	Source     string     `json:"source"`
	Message    string     `json:"message"`
	Active     bool       `json:"active"`
	OccurredAt time.Time  `json:"occurred_at"`
	ClearedAt  *time.Time `json:"cleared_at,omitempty"`
}

type PermitDecision struct {
	ID             string    `json:"id"`
	ZoneID         string    `json:"zone_id"`
	SessionID      string    `json:"session_id"`
	Generation     uint64    `json:"generation"`
	Allowed        bool      `json:"allowed"`
	Prerequisites  []string  `json:"prerequisites"`
	Failed         []string  `json:"failed"`
	EvaluatedAt    time.Time `json:"evaluated_at"`
	EvidenceDigest string    `json:"evidence_digest"`
}

type ControlResult struct {
	ZoneID         string    `json:"zone_id"`
	Revision       string    `json:"revision"`
	SupplyPercent  float64   `json:"supply_percent"`
	ExhaustPercent float64   `json:"exhaust_percent"`
	PressurePa     float64   `json:"pressure_pa"`
	Saturated      bool      `json:"saturated"`
	AppliedAt      time.Time `json:"applied_at"`
}

type AccessResult struct {
	RequestID  string    `json:"request_id"`
	ZoneID     string    `json:"zone_id"`
	SessionID  string    `json:"session_id"`
	Generation uint64    `json:"generation"`
	State      string    `json:"state"`
	DoorID     string    `json:"door_id"`
	Message    string    `json:"message"`
	Completed  time.Time `json:"completed_at"`
}
