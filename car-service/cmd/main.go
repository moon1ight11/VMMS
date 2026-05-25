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
	// загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// инициализация зависимостей
	deps, err := app.Initialize(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer deps.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	deps.OutboxService.Start(ctx)

	// ГШ
	serverErr := make(chan error, 1)
	go func() {
		if err := deps.GrpcServer.Serve(deps.Listener); err != nil {
			serverErr <- fmt.Errorf("grpc serve error: %w", err)
		}
	}()

	// регистрируем сигналы остановки
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// когда получаем сигнал об остановке
	select {
	case sig := <-quit:
		cancel()
		deps.Logger.Info("Received signal", "signal", sig.String())
	case err := <-serverErr:
		deps.Logger.Error("Server error", "error", err)
	}

	// завершаем сервер в горутине
	stopped := make(chan struct{})
	go func() {
		deps.GrpcServer.GracefulStop()
		close(stopped)
	}()
}
