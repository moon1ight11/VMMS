package autousecases

import (
	"api-gateway/internal/domain"
	"context"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
)

func (c *AutoUsecase) AddCar(
	ctx context.Context,
	userID uuid.UUID,
	userEmail string,
	brand, model string,
	year, mileage, lastOilChange int,
) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "usecase.Auto.AddCar")
	defer span.End()

	span.SetAttributes(
		attribute.String("user.id", userID.String()),
		attribute.String("user.email", userEmail),
		attribute.String("car.brand", brand),
		attribute.String("car.model", model),
	)

	car, err := c.autoRepo.AddCar(ctx, userID, userEmail, brand, model, year, mileage, lastOilChange)
	if err != nil {
		return nil, err
	}

	return car, nil
}

func (c *AutoUsecase) OilChange(ctx context.Context, carID string, userID uuid.UUID, userEmail string, mileage int) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "usecase.Auto.OilChange")
	defer span.End()

	span.SetAttributes(
		attribute.String("car.id", carID),
		attribute.String("user.id", userID.String()),
		attribute.Int("new.mileage", mileage),
	)

	car, err := c.autoRepo.OilChange(ctx, carID, userID, userEmail, mileage)
	if err != nil {
		return nil, err
	}

	return car, nil
}

func (c *AutoUsecase) GetUsersCars(ctx context.Context, userID uuid.UUID) ([]*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "usecase.Auto.GetUsersCars")
	defer span.End()

	span.SetAttributes(attribute.String("user.id", userID.String()))

	cars, err := c.autoRepo.GetUsersCars(ctx, userID)
	if err != nil {
		return nil, err
	}

	span.SetAttributes(attribute.Int("cars.count", len(cars)))

	return cars, nil
}

func (c *AutoUsecase) GetOneCar(ctx context.Context, carID string, userID uuid.UUID) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "usecase.Auto.GetOneCar")
	defer span.End()

	span.SetAttributes(
		attribute.String("car.id", carID),
		attribute.String("user.id", userID.String()),
	)

	car, err := c.autoRepo.GetOneCar(ctx, carID, userID)
	if err != nil {
		return nil, err
	}

	return car, nil
}
