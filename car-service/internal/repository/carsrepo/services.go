package carsrepo

import (
	"car-service/internal/domain"
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
)

func (r *CarsRepo) CreateCar(
	ctx context.Context,
	tx *sql.Tx,
	brand, model string,
	year, mileage, lastOilChangeMileage int,
	userID uuid.UUID,
) (uuid.UUID, error) {
	ctx, span := r.tracer.Start(ctx, "repo.Cars.CreateCar")
	defer span.End()

	id := uuid.New()

	query := `
		INSERT INTO cars (id, user_id, brand, model, year, mileage, last_oil_change_mileage) 
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := tx.ExecContext(ctx, query, id, userID, brand, model, year, mileage, lastOilChangeMileage)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return uuid.Nil, fmt.Errorf("repo.Cars.CreateCar: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return uuid.Nil, fmt.Errorf("repo.Cars.CreateCar: %w", err)
	}
	if rowsAffected == 0 {
		err := fmt.Errorf("no rows affected")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return uuid.Nil, fmt.Errorf("repo.Cars.CreateCar: %w", err)
	}

	return id, nil
}

func (r *CarsRepo) GetOneCarWTX(ctx context.Context, tx *sql.Tx, id uuid.UUID, userID uuid.UUID) (*domain.Car, error) {
	ctx, span := r.tracer.Start(ctx, "repo.Cars.GetOneCarWTX")
	defer span.End()

	var car Car

	query := `
		SELECT id, user_id, brand, model, year, mileage, last_oil_change_mileage, created_at
		FROM cars 
		WHERE id = ? AND user_id = ?
	`

	err := tx.QueryRowContext(ctx, query, id, userID).Scan(
		&car.ID,
		&car.UserID,
		&car.Brand,
		&car.Model,
		&car.Year,
		&car.Mileage,
		&car.LastOilChangeMileage,
		&car.CreatedAt,
	)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.Cars.GetOneCarWTX: %w", err)
	}

	return &domain.Car{
		ID:                   car.ID,
		UserID:               car.UserID,
		Brand:                car.Brand,
		Model:                car.Model,
		Year:                 car.Year,
		Mileage:              car.Mileage,
		LastOilChangeMileage: car.LastOilChangeMileage,
		CreatedAt:            car.CreatedAt,
	}, nil
}

func (r *CarsRepo) GetOneCar(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.Car, error) {
	ctx, span := r.tracer.Start(ctx, "repo.Cars.GetOneCar")
	defer span.End()

	var car Car

	query := `
		SELECT id, user_id, brand, model, year, mileage, last_oil_change_mileage, created_at
		FROM cars 
		WHERE id = ? AND user_id = ?
	`

	err := r.DB.QueryRowContext(ctx, query, id, userID).Scan(
		&car.ID,
		&car.UserID,
		&car.Brand,
		&car.Model,
		&car.Year,
		&car.Mileage,
		&car.LastOilChangeMileage,
		&car.CreatedAt,
	)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.Cars.GetOneCar: %w", err)
	}

	return &domain.Car{
		ID:                   car.ID,
		UserID:               car.UserID,
		Brand:                car.Brand,
		Model:                car.Model,
		Year:                 car.Year,
		Mileage:              car.Mileage,
		LastOilChangeMileage: car.LastOilChangeMileage,
		CreatedAt:            car.CreatedAt,
	}, nil
}

func (r *CarsRepo) GetAllUserCars(ctx context.Context, userID uuid.UUID) ([]*domain.Car, error) {
	ctx, span := r.tracer.Start(ctx, "repo.Cars.GetAllUserCars")
	defer span.End()

	query := `
		SELECT id, user_id, brand, model, year, mileage, last_oil_change_mileage, created_at
		FROM cars 
		WHERE user_id = ?
		ORDER BY (mileage - last_oil_change_mileage) DESC
	`

	rows, err := r.DB.QueryContext(ctx, query, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.Cars.GetAllUserCars: %w", err)
	}
	defer rows.Close()

	var cars []*domain.Car
	for rows.Next() {
		var car domain.Car
		err := rows.Scan(
			&car.ID,
			&car.UserID,
			&car.Brand,
			&car.Model,
			&car.Year,
			&car.Mileage,
			&car.LastOilChangeMileage,
			&car.CreatedAt,
		)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return nil, fmt.Errorf("repo.Cars.GetAllUserCars: %w", err)
		}
		cars = append(cars, &car)
	}

	return cars, nil
}

func (r *CarsRepo) UpdateLastOilChange(ctx context.Context, tx *sql.Tx, id uuid.UUID, userID uuid.UUID, mileage int) (*domain.Car, error) {
	ctx, span := r.tracer.Start(ctx, "repo.Cars.UpdateLastOilChange")
	defer span.End()

	query := `
		UPDATE cars 
		SET last_oil_change_mileage = ?, 
			mileage = ?,
			updated_at = NOW()
		WHERE id = ? AND user_id = ?
	`

	result, err := tx.ExecContext(ctx, query, mileage, mileage, id, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.Cars.UpdateLastOilChange: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.Cars.UpdateLastOilChange: %w", err)
	}
	if rowsAffected == 0 {
		err := fmt.Errorf("car not found or not owned by user")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.Cars.UpdateLastOilChange: %w", err)
	}

	car, err := r.GetOneCarWTX(ctx, tx, id, userID)
	if err != nil {
		return nil, fmt.Errorf("repo.Cars.UpdateLastOilChange: %w", err)
	}

	return car, nil
}
