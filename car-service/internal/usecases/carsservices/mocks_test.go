package carsservices

import (
	"car-service/internal/domain"
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type mockCarsRepo struct{}

func (m *mockCarsRepo) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return nil, nil
}
func (m *mockCarsRepo) CreateCar(ctx context.Context, tx *sql.Tx, brand, model string, year, mileage, lastOilChangeMileage int, userID uuid.UUID) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (m *mockCarsRepo) GetOneCarWTX(ctx context.Context, tx *sql.Tx, id uuid.UUID, userID uuid.UUID) (*domain.Car, error) {
	return nil, nil
}
func (m *mockCarsRepo) GetOneCar(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.Car, error) {
	return nil, nil
}
func (m *mockCarsRepo) GetAllUserCars(ctx context.Context, userID uuid.UUID) ([]*domain.Car, error) {
	return nil, nil
}
func (m *mockCarsRepo) UpdateLastOilChange(ctx context.Context, tx *sql.Tx, id uuid.UUID, userID uuid.UUID, mileage int) (*domain.Car, error) {
	return nil, nil
}

type mockOutboxRepo struct{}

func (m *mockOutboxRepo) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return nil, nil
}
func (m *mockOutboxRepo) Save(ctx context.Context, event domain.NotificationEvent, tx *sql.Tx) error {
	return nil
}
func (m *mockOutboxRepo) GetPendingMessages(ctx context.Context, tx *sql.Tx, limit int) ([]domain.OutboxMessage, error) {
	return nil, nil
}
func (m *mockOutboxRepo) MarkAsSent(ctx context.Context, tx *sql.Tx, id string) error {
	return nil
}
func (m *mockOutboxRepo) MarkAsFailed(ctx context.Context, tx *sql.Tx, id string) error {
	return nil
}
