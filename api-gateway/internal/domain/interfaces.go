package domain

import (
	"context"
	"github.com/google/uuid"
)

type UserUsecaseInterface interface {
	Register(ctx context.Context, email, password, name string) (*AuthPayload, error)
	Login(ctx context.Context, email, password string) (*AuthPayload, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error)
}

type AutoUsecaseInterface interface {
	AddCar(
		ctx context.Context,
		userId uuid.UUID,
		userEmail string,
		brand, model string,
		year, mileage, lastoilchange int,
	) (*Car, error)
	OilChange(ctx context.Context, carId string, userId uuid.UUID, userEmail string, mileage int) (*Car, error)
	GetUsersCars(ctx context.Context, userId uuid.UUID) ([]*Car, error)
	GetOneCar(ctx context.Context, carId string, userId uuid.UUID) (*Car, error)
}
