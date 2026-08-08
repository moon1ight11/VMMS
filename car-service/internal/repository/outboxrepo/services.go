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

func (r *OutboxRepo) Save(ctx context.Context, event domain.NotificationEvent, tx *sql.Tx) error {
	ctx, span := r.tracer.Start(ctx, "repo.Outbox.Save")
	defer span.End()

	payload, err := json.Marshal(event)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("repo.Outbox.Save: %w", err)
	}

	id := uuid.New().String()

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

	_, err = tx.ExecContext(
		ctx,
		query,
		id,
		event.Type,
		event.Car.ID,
		payload,
		domain.OutboxStatusPending,
		time.Now(),
	)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("repo.Outbox.Save: %w", err)
	}

	return nil
}

func (r *OutboxRepo) GetPendingMessages(ctx context.Context, tx *sql.Tx, limit int) ([]domain.OutboxMessage, error) {
	ctx, span := r.tracer.Start(ctx, "repo.Outbox.GetPendingMessages")
	defer span.End()

	query := `
    	SELECT 
       		id, 
        	event_type, 
        	aggregate_id, 
        	payload, 
        	status, 
        	created_at
    	FROM outbox_messages
    	WHERE status IN (?, ?)
    	ORDER BY created_at ASC
    	LIMIT ?
    	FOR UPDATE
		`

	rows, err := tx.QueryContext(ctx, query, domain.OutboxStatusPending, domain.OutboxStatusFailed, limit)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("repo.Outbox.GetPendingMessages: %w", err)
	}
	defer rows.Close()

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
			return nil, fmt.Errorf("repo.Outbox.GetPendingMessages: %w", err)
		}

		messages = append(messages, msg)
	}

	if err = rows.Err(); err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("repo.Outbox.GetPendingMessages: %w", err)
	}

	return messages, nil
}

func (r *OutboxRepo) MarkAsSent(ctx context.Context, tx *sql.Tx, id string) error {
	ctx, span := r.tracer.Start(ctx, "repo.Outbox.MarkAsSent")
	defer span.End()

	query := `
		UPDATE outbox_messages 
		SET status = ?, 
		    processed_at = ?
		WHERE id = ? AND status IN (?, ?)
	`

	result, err := tx.ExecContext(ctx, query, domain.OutboxStatusSent, time.Now(), id, domain.OutboxStatusPending, domain.OutboxStatusFailed)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("repo.Outbox.MarkAsSent: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("repo.Outbox.MarkAsSent: %w", err)
	}
	if rows == 0 {
		err := fmt.Errorf("message with id %s not found or already processed", id)
		span.RecordError(err)
		return fmt.Errorf("repo.Outbox.MarkAsSent: %w", err)
	}

	return nil
}

func (r *OutboxRepo) MarkAsFailed(ctx context.Context, tx *sql.Tx, id string) error {
	ctx, span := r.tracer.Start(ctx, "repo.Outbox.MarkAsFailed")
	defer span.End()

	query := `
		UPDATE outbox_messages 
		SET status = ?,
		    processed_at = ?
		WHERE id = ?
	`

	result, err := tx.ExecContext(ctx, query, domain.OutboxStatusFailed, time.Now(), id)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("repo.Outbox.MarkAsFailed: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("repo.Outbox.MarkAsFailed: %w", err)
	}
	if rows == 0 {
		err := fmt.Errorf("message with id %s not found", id)
		span.RecordError(err)
		return fmt.Errorf("repo.Outbox.MarkAsFailed: %w", err)
	}

	return nil
}
