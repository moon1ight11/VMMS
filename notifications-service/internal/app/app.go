package app

import (
	"context"
	"fmt"
	"notifications-service/internal/config"
	"notifications-service/internal/delivery/notifichandlers"
	"notifications-service/internal/repository/notificrepo"
	"notifications-service/internal/usecases/notificservices"
	"notifications-service/pkg/logger"
	"notifications-service/pkg/tracing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type dependencies struct {
	Logger          logger.Logger
	NotificRepo     *notificrepo.NotificationRepo
	NotificService  *notificservices.Notificservice
	Notifichandlers *notifichandlers.Notificationshandlers
	Router          *notifichandlers.Router
	TracerProvider  *sdktrace.TracerProvider
}

func Initialize(cfg *config.Config) (*dependencies, error) {
	log, err := logger.NewLogger(cfg.Logger, cfg.ServiceName)
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}

	tp, err := tracing.InitTracer(context.Background(), tracing.Config{
		ServiceName:    cfg.ServiceName,
		Environment:    cfg.Environment,
		SampleRate:     cfg.Tracing.SampleRate,
		JaegerEndpoint: fmt.Sprintf("%s:%s", cfg.Tracing.Host, cfg.Tracing.Port),
	})
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	tracer := tp.Tracer(cfg.ServiceName)

	notificRepo, err := notificrepo.NewNotificationRepo(cfg.NotificPath, log)
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}

	notificService := notificservices.NewNotificService(notificRepo, log)

	notificHandler := notifichandlers.NewNotificHandler(notificService, log, tracer)

	router := notifichandlers.NewRouter(notificHandler, cfg, tracer)
	router.Init()

	return &dependencies{
		Logger:          log,
		NotificRepo:     notificRepo,
		NotificService:  notificService,
		Notifichandlers: notificHandler,
		Router:          router,
		TracerProvider:  tp,
	}, nil
}
