package domain

import (
	"context"

	"github.com/google/uuid"
)

type UserRepository interface {
	CreateUser(ctx context.Context, email, passwordHash, name string) (uuid.UUID, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
}

type AutoRepository interface {
	AddCar(ctx context.Context, userID uuid.UUID, userEmail, brand, model string, year, mileage, lastOilChange int) (*Car, error)
	OilChange(ctx context.Context, carID string, userID uuid.UUID, userEmail string, mileage int) (*Car, error)
	GetUsersCars(ctx context.Context, userID uuid.UUID) ([]*Car, error)
	GetOneCar(ctx context.Context, carID string, userID uuid.UUID) (*Car, error)
}

type UserUsecaseInterface interface {
	Register(ctx context.Context, email, password, name string) (*AuthPayload, error)
	Login(ctx context.Context, email, password string) (*AuthPayload, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error)
}

type AutoUsecaseInterface interface {
	AddCar(ctx context.Context, userID uuid.UUID, userEmail, brand, model string, year, mileage, lastOilChange int) (*Car, error)
	OilChange(ctx context.Context, carID string, userID uuid.UUID, userEmail string, mileage int) (*Car, error)
	GetUsersCars(ctx context.Context, userID uuid.UUID) ([]*Car, error)
	GetOneCar(ctx context.Context, carID string, userID uuid.UUID) (*Car, error)
}
