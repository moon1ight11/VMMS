package domain

import (
	"context"
	"github.com/google/uuid"
)

type CarsUsecaseInterface interface {
	AddCar(ctx context.Context, userId uuid.UUID, userEmail, brand, model string, year, mileage, lastOilChangeMileage int) (*Car, error)
	GetOneCar(ctx context.Context, userId uuid.UUID, carId uuid.UUID) (*Car, error)
	GetUsersCars(ctx context.Context, userId uuid.UUID) ([]*Car, error)
	UpdateLastOilChange(ctx context.Context, userId uuid.UUID, carId uuid.UUID, userEmail string, mileage int) (*Car, error)
}
