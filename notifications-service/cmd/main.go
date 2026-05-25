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
	// инициализируем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config")
	}

	// инициализируем зависимости
	deps := app.NewDeps(cfg)

	// запускаем сервер
	go func() {
		deps.Logger.Info("Starting server", "port", cfg.Server.Port)
		if err := deps.Router.Start(); err != nil && err != http.ErrServerClosed {
			deps.Logger.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// ГШ
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	deps.Logger.Info("Received shutdown signal")

	// Даем время на завершение текущих запросов
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := deps.Router.Shutdown(shutdownCtx); err != nil {
		deps.Logger.Error("Server forced to shutdown", "error", err)
	}

	deps.Logger.Info("Server stopped")
}
