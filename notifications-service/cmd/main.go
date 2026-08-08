package main

import (
	"context"
	"log"
	"net/http"
	"notifications-service/internal/app"
	"notifications-service/internal/config"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	deps, err := app.Initialize(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	go func() {
		deps.Logger.Info("Server starting", "port", cfg.Server.Port)
		if err := deps.Router.Start(); err != nil && err != http.ErrServerClosed {
			deps.Logger.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	deps.Logger.Info("Received shutdown signal")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := deps.Router.Shutdown(shutdownCtx); err != nil {
		deps.Logger.Error("Server forced to shutdown", "error", err)
	}

	if err := deps.TracerProvider.Shutdown(shutdownCtx); err != nil {
		deps.Logger.Error("Tracer shutdown error", "error", err)
	}

	deps.Logger.Info("Server stopped")
}
