package outboxservices

import (
	"context"
	"fmt"
	"time"
)

func (w *OutboxWorker) Start(ctx context.Context) {
	go w.run(ctx)
}

func (w *OutboxWorker) run(ctx context.Context) {
	// запускаем тикер
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	w.logger.Info("Outbox worker started")

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Outbox worker stopped")
			return
		case <-ticker.C:
			err := w.processMessages(ctx)
			if err != nil {
				w.logger.Error("Error processing messages", "error", err)
			}
		}
	}
}

func (w *OutboxWorker) processMessages(ctx context.Context) error {
	// открываем транзакцию
	tx, err := w.outboxRepo.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error in processMessages: %w", err)
	}
	defer tx.Rollback()

	// получаем в рамках транзакции сообщения
	messages, err := w.outboxRepo.GetFailedMessages(ctx, tx, 100)
	if err != nil {
		return fmt.Errorf("error in processMessages: %w", err)
	}

	// если сообщений нет
	if len(messages) == 0 {
		return nil
	}

	for _, msg := range messages {
		// отправляем уведомление в микросервис
		err := w.notificRepo.Send(ctx, msg)
		if err != nil {
			// если не вышло - метим как проваленное
			w.outboxRepo.MarkAsFailed(ctx, tx, msg.ID)
			continue
		}

		// в рамках транзакции помечаем что отправлено
		w.logger.Info("Message sent successfully", "id", msg.ID)
		w.outboxRepo.MarkAsSent(ctx, tx, msg.ID)
	}

	// коммитим
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error in processMessages: %w", err)
	}

	return nil
}
