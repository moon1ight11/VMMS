package outboxservices

import (
	"car-service/internal/repository/notificationsrepo"
	"car-service/internal/repository/outboxrepo"
	"car-service/pkg/logger"
)

type OutboxWorker struct {
	outboxRepo  *outboxrepo.OutboxRepo
	notificRepo *notificationsrepo.NotificationClient
	logger      logger.Logger
}

func NewOutboxWorker(
	outboxRepo *outboxrepo.OutboxRepo,
	notificRepo *notificationsrepo.NotificationClient,
	logger logger.Logger,
) *OutboxWorker {
	return &OutboxWorker{
		outboxRepo:  outboxRepo,
		notificRepo: notificRepo,
		logger:      logger,
	}
}
