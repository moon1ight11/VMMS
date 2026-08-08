package domain

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type CarsRepository interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	CreateCar(ctx context.Context, tx *sql.Tx, brand, model string, year, mileage, lastOilChangeMileage int, userID uuid.UUID) (uuid.UUID, error)
	GetOneCarWTX(ctx context.Context, tx *sql.Tx, id uuid.UUID, userID uuid.UUID) (*Car, error)
	GetOneCar(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*Car, error)
	GetAllUserCars(ctx context.Context, userID uuid.UUID) ([]*Car, error)
	UpdateLastOilChange(ctx context.Context, tx *sql.Tx, id uuid.UUID, userID uuid.UUID, mileage int) (*Car, error)
}

type OutboxRepository interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
	Save(ctx context.Context, event NotificationEvent, tx *sql.Tx) error
	GetPendingMessages(ctx context.Context, tx *sql.Tx, limit int) ([]OutboxMessage, error)
	MarkAsSent(ctx context.Context, tx *sql.Tx, id string) error
	MarkAsFailed(ctx context.Context, tx *sql.Tx, id string) error
}

type NotificationRepository interface {
	Send(ctx context.Context, msg OutboxMessage) error
}

type CarsUsecaseInterface interface {
	AddCar(ctx context.Context, userID uuid.UUID, userEmail, brand, model string, year, mileage, lastOilChangeMileage int) (*Car, error)
	GetOneCar(ctx context.Context, userID uuid.UUID, carID uuid.UUID) (*Car, error)
	GetUsersCars(ctx context.Context, userID uuid.UUID) ([]*Car, error)
	UpdateLastOilChange(ctx context.Context, userID uuid.UUID, carID uuid.UUID, userEmail string, mileage int) (*Car, error)
}
