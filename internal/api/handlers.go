package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
	"github.com/wyw14/cry-150/internal/service"
)

type ControlPlane interface {
	Status() service.Status
	Operations() []model.OperationRecord
	Equipment() []model.EquipmentStatus
	Interlocks() []model.InterlockStatus
	Incidents() []model.Incident
	ChangeZoneMode(context.Context, string, model.ZoneMode, string) (model.OperationRecord, error)
	Admit(context.Context, string, string, string) (model.AccessResult, error)
	RunDecon(context.Context, string, bool) error
	ClearIncident(string) error
	DefaultZoneRoom() (string, string)
	Context() context.Context
}

type Handlers struct {
	runtime     ControlPlane
	coordinator *Coordinator
}

func NewHandlers(runtime ControlPlane, coordinator *Coordinator) *Handlers {
	return &Handlers{runtime: runtime, coordinator: coordinator}
}

func (h *Handlers) Health(response http.ResponseWriter, request *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"status": "ok", "request_id": uuid.NewString()})
}

func (h *Handlers) Status(response http.ResponseWriter, request *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"runtime": h.runtime.Status(), "published": h.coordinator.Cache()})
}

func (h *Handlers) Operations(response http.ResponseWriter, request *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"items": h.runtime.Operations()})
}

func (h *Handlers) Equipment(response http.ResponseWriter, request *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"items": h.runtime.Equipment()})
}

func (h *Handlers) Interlocks(response http.ResponseWriter, request *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"items": h.runtime.Interlocks()})
}

func (h *Handlers) Incidents(response http.ResponseWriter, request *http.Request) {
	writeJSON(response, http.StatusOK, map[string]any{"items": h.runtime.Incidents()})
}

func (h *Handlers) ClearIncident(response http.ResponseWriter, request *http.Request, incidentID string) {
	if err := h.runtime.ClearIncident(incidentID); err != nil {
		writeFailure(response, err)
		return
	}
	writeJSON(response, http.StatusOK, map[string]string{"status": "cleared", "incident_id": incidentID})
}

func (h *Handlers) RunDecon(response http.ResponseWriter, request *http.Request, zoneID string) {
	var input struct {
		FailDose bool `json:"fail_dose"`
	}
	if err := decodeJSON(request, &input); err != nil {
		writeFailure(response, err)
		return
	}
	if err := h.runtime.RunDecon(request.Context(), zoneID, input.FailDose); err != nil {
		writeFailure(response, err)
		return
	}
	writeJSON(response, http.StatusAccepted, map[string]string{"status": "complete", "zone_id": zoneID})
}

func (h *Handlers) ChangeMode(response http.ResponseWriter, request *http.Request, zoneID string) {
	var input struct {
		Mode  model.ZoneMode `json:"mode"`
		Actor string         `json:"actor"`
	}
	if err := decodeJSON(request, &input); err != nil {
		writeFailure(response, err)
		return
	}
	record, err := h.runtime.ChangeZoneMode(request.Context(), zoneID, input.Mode, input.Actor)
	if err != nil {
		writeFailure(response, err)
		return
	}
	writeJSON(response, http.StatusAccepted, record)
}

func (h *Handlers) Admit(response http.ResponseWriter, request *http.Request) {
	var input struct {
		ZoneID     string `json:"zone_id"`
		RoomID     string `json:"room_id"`
		RequestKey string `json:"request_key"`
	}
	if err := decodeJSON(request, &input); err != nil {
		writeFailure(response, err)
		return
	}
	if input.ZoneID == "" || input.RoomID == "" {
		input.ZoneID, input.RoomID = h.runtime.DefaultZoneRoom()
	}
	if input.RequestKey == "" {
		input.RequestKey = uuid.NewString()
	}
	result, err := h.runtime.Admit(request.Context(), input.ZoneID, input.RoomID, input.RequestKey)
	if err != nil {
		writeFailure(response, DoorBoundaryError(input.RoomID+":inner", err))
		return
	}
	writeJSON(response, http.StatusOK, result)
}

func (h *Handlers) PressureWatch(response http.ResponseWriter, request *http.Request) {
	updates, err := h.coordinator.OpenPressureWatch(request.Context())
	if err != nil {
		writeFailure(response, err)
		return
	}
	response.Header().Set("Content-Type", "application/x-ndjson")
	flusher, _ := response.(http.Flusher)
	encoder := json.NewEncoder(response)
	for {
		select {
		case <-request.Context().Done():
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			if err := encoder.Encode(update); err != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}

func decodeJSON(request *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return &APIError{Status: http.StatusBadRequest, Code: "invalid_json", Message: fmt.Sprintf("invalid request body: %v", err), Cause: err}
	}
	return nil
}

func writeFailure(response http.ResponseWriter, err error) {
	status := HTTPStatus(err)
	writeJSON(response, status, map[string]any{"error": err.Error(), "status": status})
}

func writeJSON(response http.ResponseWriter, status int, payload any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(payload)
}
