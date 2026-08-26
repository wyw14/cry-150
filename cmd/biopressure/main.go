package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/wyw14/cry-150/internal/api"
	"github.com/wyw14/cry-150/internal/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	address := os.Getenv("BIOPRESSURE_ADDR")
	if address == "" {
		address = "127.0.0.1:21250"
	}
	dataDir := os.Getenv("BIOPRESSURE_DATA_DIR")
	if dataDir == "" {
		dataDir = filepath.Join(os.TempDir(), "biopressure-data")
	}
	runtime, err := service.NewRuntime(ctx, dataDir, time.Now)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := runtime.RecoverOrInitialize(ctx); err != nil {
		log.Fatal(err)
	}
	cache := api.NewStatusCache()
	coordinator := api.NewCoordinator(cache, runtime.PressureState, runtime.Context())
	coordinator.Refresh(runtime.Zones.All())
	handlers := api.NewHandlers(runtime, coordinator)
	server := &http.Server{
		Addr: address, Handler: api.NewRouter(handlers, "web"),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	log.Printf("BioPressure listening on %s", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	if err := runtime.Close(); err != nil {
		log.Printf("runtime close: %v", err)
	}
}
