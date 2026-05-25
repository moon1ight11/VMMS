package app

import (
	"log"
	"notifications-service/internal/config"
	"notifications-service/internal/delivery/notifichandlers"
	"notifications-service/internal/repository/notificrepo"
	"notifications-service/internal/usecases/notificservices"
	"notifications-service/pkg/logger"
)

type Dependencies struct {
	Logger          logger.Logger
	NotificRepo     *notificrepo.NotificationRepo
	NotificService  *notificservices.Notificservice
	Notifichandlers *notifichandlers.Notificationshandlers
	Router          *notifichandlers.Router
}

func NewDeps(cfg *config.Config) *Dependencies {
	// инициализируем логгер
	logger, err := logger.NewLogger(cfg.Logger, cfg.ServiceName)
	if err != nil {
		log.Fatalf("Failed to load logger: %v", err)
	}

	// инициализируем репозиторий
	notificRepo, err := notificrepo.NewNotificationRepo(cfg.NotificPath, logger)
	if err != nil {
		log.Fatalf("Failed to create file storage: %v", err)
	}

	// инициализируем сервисы
	notificService := notificservices.NewNotificService(notificRepo, logger)

	// инициализируем слой доставки
	notificHandler := notifichandlers.NewNotificHandler(notificService, logger)

	// инициализируем роутер и роуты
	router := notifichandlers.NewRouter(notificHandler, cfg)
	router.Init()

	return &Dependencies{
		Logger:          logger,
		NotificRepo:     notificRepo,
		NotificService:  notificService,
		Notifichandlers: notificHandler,
		Router:          router,
	}
}
