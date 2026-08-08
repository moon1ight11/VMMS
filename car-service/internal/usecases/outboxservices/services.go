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
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	w.logger.Info("Outbox worker started")

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Outbox worker stopped")
			return
		case <-ticker.C:
			if err := w.processMessages(ctx); err != nil {
				w.logger.Error("Failed to process outbox messages", "error", err)
			}
		}
	}
}

func (w *OutboxWorker) processMessages(ctx context.Context) error {
	tx, err := w.outboxRepo.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("outbox.processMessages: %w", err)
	}
	defer tx.Rollback()

	messages, err := w.outboxRepo.GetPendingMessages(ctx, tx, 100)
	if err != nil {
		return fmt.Errorf("outbox.processMessages: %w", err)
	}

	if len(messages) == 0 {
		return nil
	}

	for _, msg := range messages {
		if err := w.notificRepo.Send(ctx, msg); err != nil {
			w.logger.Error("Failed to send notification", "messageID", msg.ID, "error", err)
			if markErr := w.outboxRepo.MarkAsFailed(ctx, tx, msg.ID); markErr != nil {
				w.logger.Error("Failed to mark message as failed", "messageID", msg.ID, "error", markErr)
			}
			continue
		}

		w.logger.Info("Notification sent successfully", "messageID", msg.ID)
		if err := w.outboxRepo.MarkAsSent(ctx, tx, msg.ID); err != nil {
			w.logger.Error("Failed to mark message as sent", "messageID", msg.ID, "error", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("outbox.processMessages: %w", err)
	}

	return nil
}
