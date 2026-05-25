package outboxrepo

import (
	"car-service/internal/domain"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// сохранение сообщения в аутбокс
func (r *OutboxRepo) Save(ctx context.Context, event domain.NotificationEvent, tx *sql.Tx) error {
	// задаем начальный спан для аутбокса
	ctx, span := r.tracer.Start(ctx, "OutboxRepo.Save")
	defer span.End()

	// маршалим событие
	payload, err := json.Marshal(event)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// генерируем айдишник для события
	id := uuid.New().String()

	// моделируем зарпос
	query := `
				INSERT INTO outbox_messages (
					id, 
					event_type, 
					aggregate_id, 
					payload, 
					status, 
					created_at
				) VALUES (?, ?, ?, ?, ?, ?)
			`

	// выполняем запрос
	_, err = tx.ExecContext(
		ctx,
		query,
		id,
		event.Type,
		event.Car.Id,
		payload,
		domain.StatusFailed,
		time.Now(),
	)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to save outbox message: %w", err)
	}

	return nil
}

// получение неотправленных сообщений
func (r *OutboxRepo) GetFailedMessages(ctx context.Context, tx *sql.Tx, limit int) ([]domain.OutboxMessage, error) {
	// задаем начальный спан для аутбокса
	ctx, span := r.tracer.Start(ctx, "OutboxRepo.GetFailedMessages")
	defer span.End()

	// моделируем запрос
	query := `
		SELECT 
			id, 
			event_type, 
			aggregate_id, 
			payload, 
			status, 
			created_at
		FROM outbox_messages
		WHERE status IN ('failed')
		ORDER BY created_at ASC
		LIMIT ?
	`

	// выполняем
	rows, err := tx.QueryContext(ctx, query, limit)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("failed to query failed messages: %w", err)
	}
	defer rows.Close()

	// собираем срез из событий
	var messages []domain.OutboxMessage
	for rows.Next() {
		var msg domain.OutboxMessage

		err := rows.Scan(
			&msg.ID,
			&msg.EventType,
			&msg.AggregateID,
			&msg.Payload,
			&msg.Status,
			&msg.CreatedAt,
		)
		if err != nil {
			span.RecordError(err)
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}

		messages = append(messages, msg)
	}

	if err = rows.Err(); err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return messages, nil
}

// пометка сообщения как отправленного
func (r *OutboxRepo) MarkAsSent(ctx context.Context, tx *sql.Tx, id string) error {
	// задаем начальный спан для аутбокса
	ctx, span := r.tracer.Start(ctx, "OutboxRepo.MarkAsSent")
	defer span.End()

	// моделируем запрос
	query := `
		UPDATE outbox_messages 
		SET status = ?, 
		    processed_at = ?
		WHERE id = ? AND status IN ('pending', 'failed')
	`

	// выполняем запрос
	result, err := tx.ExecContext(ctx, query, domain.StatusSent, time.Now(), id)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to mark message as sent: %w", err)
	}

	// проверяем, что что-то поменяли
	rows, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		span.RecordError(err)
		return fmt.Errorf("message with id %s not found or already processed", id)
	}

	return nil
}

// пометка о том что сообщение не отправилось
func (r *OutboxRepo) MarkAsFailed(ctx context.Context, tx *sql.Tx, id string) error {
	// задаем начальный спан для аутбокса
	ctx, span := r.tracer.Start(ctx, "OutboxRepo.MarkAsFailed")
	defer span.End()

	query := `
		UPDATE outbox_messages 
		SET status = ?,
		    processed_at = ?
		WHERE id = ?
	`

	result, err := tx.ExecContext(ctx, query, domain.StatusFailed, time.Now(), id)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to mark message as failed: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		span.RecordError(err)
		return fmt.Errorf("message with id %s not found", id)
	}

	return nil
}
