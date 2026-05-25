package domain

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

type Car struct {
	Id                   uuid.UUID `json:"id"`
	UserId               uuid.UUID `json:"user_id"`
	Brand                string    `json:"brand"`
	Model                string    `json:"model"`
	Year                 int       `json:"year"`
	Mileage              int       `json:"mileage"`
	LastOilChangeMileage int       `json:"lastOilChangeMileage"`
	CreatedAt            time.Time `json:"created_at"`
}

type NotificationEvent struct {
	Type         string            `json:"type"`
	UserEmail    string            `json:"user_email"`
	Car          Car               `json:"car"`
	CreatedAt    time.Time         `json:"created_at"`
}

type OutboxMessage struct {
	ID          string          `json:"id"`
	EventType   string          `json:"event_type"`
	AggregateID string          `json:"aggregate_id"`
	Payload     json.RawMessage `json:"payload"`
	Status      string          `json:"status"`
	RetryCount  int             `json:"retry_count"`
	CreatedAt   time.Time       `json:"created_at"`
	ProcessedAt *time.Time      `json:"processed_at,omitempty"`
	LastError   *string         `json:"last_error,omitempty"`
}

const (
	StatusSent    = "sent"
	StatusFailed  = "failed"
)

const (
	NotificTypeCarRegistered = "car_registered"
	NotificTypeOilChange     = "oil_change"
)
