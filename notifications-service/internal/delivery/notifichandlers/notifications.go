package notifichandlers

import (
	"notifications-service/internal/usecases/notificservices"
	"notifications-service/pkg/logger"

	"go.opentelemetry.io/otel/trace"
)

type Notificationshandlers struct {
	notificServices *notificservices.Notificservice
	logger          logger.Logger
	tracer          trace.Tracer
}

func NewNotificHandler(notificServices *notificservices.Notificservice, logger logger.Logger, tracer trace.Tracer) *Notificationshandlers {
	return &Notificationshandlers{
		notificServices: notificServices,
		logger:          logger,
		tracer:          tracer,
	}
}
