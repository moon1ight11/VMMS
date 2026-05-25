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

// добавление авто
func (c *AutoUsecase) AddCar(
	ctx context.Context,
	userId uuid.UUID,
	userEmail string,
	brand, model string,
	year, mileage, lastOilChangeMileage int,
) (*domain.Car, error) {
	// создаем начальный спан для юзкейса
	ctx, span := c.tracer.Start(ctx, "Usecase.AddCar")
	defer span.End()

	// валидация входных данных
	if brand == "" {
		span.RecordError(fmt.Errorf("error in AddCarUsecase: brand is empty"))
		span.SetStatus(codes.Error, fmt.Errorf("error in AddCarUsecase: brand is empty").Error())
		return nil, fmt.Errorf("error in AddCarUsecase: brand is empty")
	}
	if model == "" {
		span.RecordError(fmt.Errorf("error in AddCarUsecase: model is empty"))
		span.SetStatus(codes.Error, fmt.Errorf("error in AddCarUsecase: model is empty").Error())
		return nil, fmt.Errorf("error in AddCarUsecase: model is empty")
	}
	if year <= 0 {
		span.RecordError(fmt.Errorf("error in AddCarUsecase: year is empty"))
		span.SetStatus(codes.Error, fmt.Errorf("error in AddCarUsecase: year is empty").Error())
		return nil, fmt.Errorf("error in AddCarUsecase: year is empty or negative")
	}
	if mileage <= 0 {
		span.RecordError(fmt.Errorf("error in AddCarUsecase: mileage is empty"))
		span.SetStatus(codes.Error, fmt.Errorf("error in AddCarUsecase: mileage is empty").Error())
		return nil, fmt.Errorf("error in AddCarUsecase: mileage is empty or negative")
	}
	if lastOilChangeMileage <= 0 {
		span.RecordError(fmt.Errorf("error in AddCarUsecase: lastOilChangeMileage is empty"))
		span.SetStatus(codes.Error, fmt.Errorf("error in AddCarUsecase: lastOilChangeMileage is empty").Error())
		return nil, fmt.Errorf("error in AddCarUsecase: lastOilChangeMileage is empty or negative")
	}

	// начинаем транзакцию
	tx, err := c.outboxrepo.DB.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	defer tx.Rollback()

	// добавление авто в репозиторий с автомобилями
	carId, err := c.carsRepo.CreateCar(ctx, tx, brand, model, year, mileage, lastOilChangeMileage, userId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in AddCarUsecase: %w", err)
	}

	// получаем машмну по айди
	car, err := c.carsRepo.GetOneCarWTX(ctx, tx, carId, userId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in AddCarUsecase: %w", err)
	}

	// собираем событие
	event := domain.NotificationEvent{
		Type: "car_added",
		Car: domain.Car{
			Id:                   car.Id,
			UserId:               car.UserId,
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

	// добавляем событие в аутбокс репозиторий
	err = c.outboxrepo.Save(ctx, event, tx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in AddCarUsecase: %w", err)
	}

	// делаем коммит
	if err := tx.Commit(); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in AddCarUsecase: %w", err)
	}

	// возврат модели авто
	return car, nil
}

// получение одного авто
func (c *AutoUsecase) GetOneCar(ctx context.Context, userId uuid.UUID, carId uuid.UUID) (*domain.Car, error) {
	// создаем начальный спан для юзкейса
	ctx, span := c.tracer.Start(ctx, "Usecase.GetOneCar")
	defer span.End()

	// получение авто из репо
	car, err := c.carsRepo.GetOneCar(ctx, carId, userId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetOneCarUsecase: %w", err)
	}

	// возврат модели авто
	return car, nil
}

// получение всех авто пользователя
func (c *AutoUsecase) GetUsersCars(ctx context.Context, userId uuid.UUID) ([]*domain.Car, error) {
	// создаем начальный спан для юзкейса
	ctx, span := c.tracer.Start(ctx, "Usecase.GetUsersCars")
	defer span.End()

	// получаем список моделей из репо
	cars, err := c.carsRepo.GetAllUserCars(ctx, userId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetUsersCarsUsecase: %w", err)
	}

	// возвращаем
	return cars, nil
}

// замена масла
func (c *AutoUsecase) UpdateLastOilChange(ctx context.Context, userId uuid.UUID, carId uuid.UUID, userEmail string, mileage int) (*domain.Car, error) {
	// создаем начальный спан для юзкейса
	ctx, span := c.tracer.Start(ctx, "Usecase.UpdateLastOilChange")
	defer span.End()

	// создаем транзакцию
	tx, err := c.outboxrepo.DB.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	defer tx.Rollback()

	// получаем машину из бд
	car, err := c.carsRepo.GetOneCarWTX(ctx, tx, carId, userId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in UpdateLastOilChangeUsecase: %w", err)
	}

	// проверяем, чтобы текущий пробег был больше того что пришел
	if mileage < car.Mileage {
		span.RecordError(fmt.Errorf("error in UpdateLastOilChangeUsecase: mileage less than must be"))
		span.SetStatus(codes.Error, fmt.Errorf("error in UpdateLastOilChangeUsecase: mileage less than must be").Error())
		return nil, fmt.Errorf("error in UpdateLastOilChangeUsecase: mileage less than must be")
	}

	// обновляем пробег
	car, err = c.carsRepo.UpdateLastOilChange(ctx, tx, carId, userId, mileage)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in UpdateLastOilChangeUsecase: %w", err)
	}

	// собираем событие
	event := domain.NotificationEvent{
		Type: "oil_changed",
		Car: domain.Car{
			Id:                   car.Id,
			UserId:               car.UserId,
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
	
	// отправляем событие в аутбокс репозторий
	err = c.outboxrepo.Save(ctx, event, tx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in UpdateLastOilChangeUsecase: %w", err)
	}

	// коммитим
	if err := tx.Commit(); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in UpdateLastOilChangeUsecase: %w", err)
	}

	return car, nil
}
