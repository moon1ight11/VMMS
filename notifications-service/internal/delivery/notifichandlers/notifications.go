package notifichandlers

import (
	"notifications-service/internal/usecases/notificservices"
	"notifications-service/pkg/logger"
)

type Notificationshandlers struct {
	notificServices *notificservices.Notificservice
	logger          logger.Logger
}

func NewNotificHandler(notificServices *notificservices.Notificservice, logger logger.Logger) *Notificationshandlers {
	return &Notificationshandlers{
		notificServices: notificServices,
		logger:          logger,
	}
}
