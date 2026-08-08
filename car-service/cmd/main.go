package main

import (
	"car-service/internal/app"
	"car-service/internal/config"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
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
	defer deps.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	deps.OutboxService.Start(ctx)

	serverErr := make(chan error, 1)
	go func() {
		if err := deps.GrpcServer.Serve(deps.Listener); err != nil {
			serverErr <- fmt.Errorf("grpc serve: %w", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		deps.Logger.Info("Received shutdown signal", "signal", sig.String())
	case err := <-serverErr:
		deps.Logger.Error("Server error", "error", err)
	}

	cancel()

	stopped := make(chan struct{})
	go func() {
		deps.GrpcServer.GracefulStop()
		close(stopped)
	}()

	<-stopped
	deps.Logger.Info("Server stopped")
}
