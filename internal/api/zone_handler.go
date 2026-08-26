package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ZoneHandler struct {
	handlers *Handlers
}

func NewZoneHandler(handlers *Handlers) *ZoneHandler {
	return &ZoneHandler{handlers: handlers}
}

func (h *ZoneHandler) ChangeMode(response http.ResponseWriter, request *http.Request) {
	zoneID := chi.URLParam(request, "zoneID")
	h.handlers.ChangeMode(response, request, zoneID)
}

func (h *ZoneHandler) Status(response http.ResponseWriter, request *http.Request) {
	h.handlers.Status(response, request)
}
