package carsservices

import (
	"car-service/internal/domain"
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
)

func (c *AutoUsecase) AddCar(
	ctx context.Context,
	userID uuid.UUID,
	userEmail string,
	brand, model string,
	year, mileage, lastOilChangeMileage int,
) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "usecase.Cars.AddCar")
	defer span.End()

	if brand == "" {
		err := fmt.Errorf("brand is empty")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.AddCar: %w", err)
	}
	if model == "" {
		err := fmt.Errorf("model is empty")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.AddCar: %w", err)
	}
	if year <= 0 {
		err := fmt.Errorf("year is empty or negative")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.AddCar: %w", err)
	}
	if mileage <= 0 {
		err := fmt.Errorf("mileage is empty or negative")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.AddCar: %w", err)
	}
	if lastOilChangeMileage <= 0 {
		err := fmt.Errorf("lastOilChangeMileage is empty or negative")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.AddCar: %w", err)
	}

	tx, err := c.carsRepo.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.AddCar: %w", err)
	}
	defer tx.Rollback()

	carID, err := c.carsRepo.CreateCar(ctx, tx, brand, model, year, mileage, lastOilChangeMileage, userID)
	if err != nil {
		return nil, err
	}

	car, err := c.carsRepo.GetOneCarWTX(ctx, tx, carID, userID)
	if err != nil {
		return nil, err
	}

	event := domain.NotificationEvent{
		Type: domain.EventTypeCarAdded,
		Car: domain.Car{
			ID:                   car.ID,
			UserID:               car.UserID,
			Brand:                car.Brand,
			Model:                car.Model,
			Year:                 car.Year,
			Mileage:              mileage,
			LastOilChangeMileage: car.LastOilChangeMileage,
			CreatedAt:            car.CreatedAt,
		},
		UserEmail: userEmail,
		CreatedAt: time.Now(),
	}

	if err := c.outboxRepo.Save(ctx, event, tx); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.AddCar: %w", err)
	}

	return car, nil
}

func (c *AutoUsecase) GetOneCar(ctx context.Context, userID uuid.UUID, carID uuid.UUID) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "usecase.Cars.GetOneCar")
	defer span.End()

	car, err := c.carsRepo.GetOneCar(ctx, carID, userID)
	if err != nil {
		return nil, err
	}

	return car, nil
}

func (c *AutoUsecase) GetUsersCars(ctx context.Context, userID uuid.UUID) ([]*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "usecase.Cars.GetUsersCars")
	defer span.End()

	cars, err := c.carsRepo.GetAllUserCars(ctx, userID)
	if err != nil {
		return nil, err
	}

	return cars, nil
}

func (c *AutoUsecase) UpdateLastOilChange(ctx context.Context, userID uuid.UUID, carID uuid.UUID, userEmail string, mileage int) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "usecase.Cars.UpdateLastOilChange")
	defer span.End()

	tx, err := c.carsRepo.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.UpdateLastOilChange: %w", err)
	}
	defer tx.Rollback()

	car, err := c.carsRepo.GetOneCarWTX(ctx, tx, carID, userID)
	if err != nil {
		return nil, err
	}

	if mileage < car.Mileage {
		err := fmt.Errorf("mileage less than current")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.UpdateLastOilChange: %w", err)
	}

	car, err = c.carsRepo.UpdateLastOilChange(ctx, tx, carID, userID, mileage)
	if err != nil {
		return nil, err
	}

	event := domain.NotificationEvent{
		Type: domain.EventTypeOilChanged,
		Car: domain.Car{
			ID:                   car.ID,
			UserID:               car.UserID,
			Brand:                car.Brand,
			Model:                car.Model,
			Year:                 car.Year,
			Mileage:              mileage,
			LastOilChangeMileage: car.LastOilChangeMileage,
			CreatedAt:            car.CreatedAt,
		},
		UserEmail: userEmail,
		CreatedAt: time.Now(),
	}

	if err := c.outboxRepo.Save(ctx, event, tx); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("usecase.Cars.UpdateLastOilChange: %w", err)
	}

	return car, nil
}
