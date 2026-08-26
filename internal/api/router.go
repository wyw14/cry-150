package api

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(handlers *Handlers, webRoot string) http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(30 * time.Second))
	router.Get("/healthz", handlers.Health)
	router.Route("/api", func(api chi.Router) {
		api.Get("/status", handlers.Status)
		api.Get("/operations", handlers.Operations)
		api.Get("/equipment", handlers.Equipment)
		api.Get("/interlocks", handlers.Interlocks)
		api.Get("/incidents", handlers.Incidents)
		api.Post("/incidents/{incidentID}/clear", func(response http.ResponseWriter, request *http.Request) {
			handlers.ClearIncident(response, request, chi.URLParam(request, "incidentID"))
		})
		api.Get("/pressure/watch", handlers.PressureWatch)
		api.Post("/access", handlers.Admit)
		zoneHandler := NewZoneHandler(handlers)
		api.Get("/zones", zoneHandler.Status)
		api.Post("/zones/{zoneID}/mode", zoneHandler.ChangeMode)
		api.Post("/zones/{zoneID}/decon", func(response http.ResponseWriter, request *http.Request) {
			handlers.RunDecon(response, request, chi.URLParam(request, "zoneID"))
		})
	})
	pages := http.FileServer(http.Dir(webRoot))
	router.Get("/", func(response http.ResponseWriter, request *http.Request) {
		http.Redirect(response, request, "/operations.html", http.StatusTemporaryRedirect)
	})
	router.Handle("/assets/*", pages)
	for _, name := range []string{"operations.html", "equipment.html", "interlocks.html", "incidents.html"} {
		path := "/" + name
		local := filepath.Join(webRoot, name)
		router.Get(path, func(response http.ResponseWriter, request *http.Request) {
			http.ServeFile(response, request, local)
		})
	}
	return router
}
