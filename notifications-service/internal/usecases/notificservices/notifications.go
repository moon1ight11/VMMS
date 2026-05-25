package notificservices

import (
	"notifications-service/internal/repository/notificrepo"
	"notifications-service/pkg/logger"
)

type Notificservice struct {
	notificRepo *notificrepo.NotificationRepo
	logger      logger.Logger
}

func NewNotificService(notificRepo *notificrepo.NotificationRepo, logger logger.Logger) *Notificservice {
	return &Notificservice{
		notificRepo: notificRepo,
		logger:      logger,
	}
}
