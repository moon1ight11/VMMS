package outboxservices

import (
	"car-service/internal/domain"
	"car-service/pkg/logger"
)

type OutboxWorker struct {
	outboxRepo  domain.OutboxRepository
	notificRepo domain.NotificationRepository
	logger      logger.Logger
}

func NewOutboxWorker(
	outboxRepo domain.OutboxRepository,
	notificRepo domain.NotificationRepository,
	logger logger.Logger,
) *OutboxWorker {
	return &OutboxWorker{
		outboxRepo:  outboxRepo,
		notificRepo: notificRepo,
		logger:      logger,
	}
}
