package carsrepo

import (
	"car-service/internal/domain"
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
)

// добавляем авто в бд
func (db *CarsRepo) CreateCar(
	ctx context.Context,
	tx *sql.Tx,
	brand, model string,
	year, mileage, lastOilChangeMileage int,
	userId uuid.UUID,
) (uuid.UUID, error) {
	// отмечаем начальный спан для репозитория
	ctx, span := db.tracer.Start(ctx, "CarsRepo.CreateCar")
	defer span.End()

	// генерируем id
	id := uuid.New()

	// моделируем запрос
	query := `
        		INSERT INTO cars (id, user_id, brand, model, year, mileage, last_oil_change_mileage) 
       			VALUES (?, ?, ?, ?, ?, ?, ?)
    		`

	// выполянем запрос
	result, err := tx.ExecContext(ctx, query, id, userId, brand, model, year, mileage, lastOilChangeMileage)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return uuid.Nil, fmt.Errorf("error in CreateCar: %w", err)
	}

	// проверяем, что строка вставилась
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return uuid.Nil, fmt.Errorf("error in CreateCar: %w", err)
	}
	if rowsAffected == 0 {
		span.RecordError(fmt.Errorf("error in CreateCar: no rows affected"))
		span.SetStatus(codes.Error, fmt.Errorf("error in CreateCar: no rows affected").Error())
		return uuid.Nil, fmt.Errorf("error in CreateCar: no rows affected")
	}

	// возвращаем айди
	return id, nil
}

// получаем один авто (с тарнзакцией)
func (db *CarsRepo) GetOneCarWTX(ctx context.Context, tx *sql.Tx, id uuid.UUID, userId uuid.UUID) (*domain.Car, error) {
	// отмечаем начальный спан для репозитория
	ctx, span := db.tracer.Start(ctx, "CarsRepo.GetOneCarWTX")
	defer span.End()

	var car Car

	// моделируем запрос
	query := `
        	SELECT id, user_id, brand, model, year, mileage, last_oil_change_mileage, created_at
      	 	FROM cars 
        	WHERE id = ? AND user_id = ?
			`

	// выполняем запрос
	err := tx.QueryRowContext(ctx, query, id, userId).Scan(
		&car.Id,
		&car.UserId,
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
		return nil, fmt.Errorf("error in GetOneCarWTX: %w", err)
	}

	return &domain.Car{
		Id:                   car.Id,
		UserId:               car.UserId,
		Brand:                car.Brand,
		Model:                car.Model,
		Year:                 car.Year,
		Mileage:              car.Mileage,
		LastOilChangeMileage: car.LastOilChangeMileage,
		CreatedAt:            car.CreatedAt,
	}, nil
}

// получаем один авто (без транзакции)
func (db *CarsRepo) GetOneCar(ctx context.Context, id uuid.UUID, userId uuid.UUID) (*domain.Car, error) {
	// отмечаем начальный спан для репозитория
	ctx, span := db.tracer.Start(ctx, "CarsRepo.GetOneCar")
	defer span.End()

	var car Car

	// моделируем запрос
	query := `
        	SELECT id, user_id, brand, model, year, mileage, last_oil_change_mileage, created_at
      	 	FROM cars 
        	WHERE id = ? AND user_id = ?
			`

	// выполняем запрос
	err := db.DB.QueryRowContext(ctx, query, id, userId).Scan(
		&car.Id,
		&car.UserId,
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
		return nil, fmt.Errorf("error in GetOneCar: %w", err)
	}

	return &domain.Car{
		Id:                   car.Id,
		UserId:               car.UserId,
		Brand:                car.Brand,
		Model:                car.Model,
		Year:                 car.Year,
		Mileage:              car.Mileage,
		LastOilChangeMileage: car.LastOilChangeMileage,
		CreatedAt:            car.CreatedAt,
	}, nil
}

// получаем все авто пользователя
func (db *CarsRepo) GetAllUserCars(ctx context.Context, userId uuid.UUID) ([]*domain.Car, error) {
	// отмечаем начальный спан для репозитория
	ctx, span := db.tracer.Start(ctx, "CarsRepo.GetAllUserCars")
	defer span.End()

	// моделируем запрос
	query := `
        SELECT id, user_id, brand, model, year, mileage, last_oil_change_mileage, created_at
        FROM cars 
        WHERE user_id = ?
        ORDER BY (mileage-last_oil_change_mileage) DESC
    `

	// выполняем запрос
	rows, err := db.DB.QueryContext(ctx, query, userId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetAllUserCars: %w", err)
	}
	defer rows.Close()

	// итерируем по результатам
	var cars []*domain.Car
	for rows.Next() {
		var car domain.Car
		err := rows.Scan(
			&car.Id,
			&car.UserId,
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
			return nil, fmt.Errorf("error in GetAllUserCars: %w", err)
		}
		cars = append(cars, &car)
	}

	return cars, nil
}

// обновляем дату и пробег последней замены масла
func (db *CarsRepo) UpdateLastOilChange(ctx context.Context, tx *sql.Tx, id uuid.UUID, userId uuid.UUID, mileage int) (*domain.Car, error) {
	// отмечаем начальный спан для репозитория
	ctx, span := db.tracer.Start(ctx, "CarsRepo.UpdateLastOilChange")
	defer span.End()

	// моделируем запрос
	query := `
        UPDATE cars 
        SET last_oil_change_mileage = ?, 
			mileage = ?,
            updated_at = NOW()
        WHERE id = ? AND user_id = ?
    		`

	// обновляем нужные строки с проверкой на юзера
	result, err := tx.ExecContext(ctx, query, mileage, mileage, id, userId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in UpdateLastOilChange: %w", err)
	}

	// проверка, что что-то обновилось
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in UpdateLastOilChange: %w", err)
	}
	if rowsAffected == 0 {
		span.RecordError(fmt.Errorf("error in UpdateLastOilChange: car not found or not owned by user"))
		span.SetStatus(codes.Error, fmt.Errorf("error in UpdateLastOilChange: car not found or not owned by user").Error())
		return nil, fmt.Errorf("error in UpdateLastOilChange: car not found or not owned by user")
	}

	// получаем обновленное авто
	car, err := db.GetOneCarWTX(ctx, tx, id, userId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in UpdateLastOilChange: %w", err)
	}

	return car, nil
}
