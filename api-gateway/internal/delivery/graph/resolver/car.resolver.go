package resolver

import (
	graphmodel "api-gateway/internal/delivery/graph/model"
	"api-gateway/internal/delivery/middleware"
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// CarRegister is the resolver for the carRegister field.
func (r *mutationResolver) CarRegister(
	ctx context.Context,
	brand string,
	model string,
	year int,
	mileage int,
	lastOilChangeMileage int,
) (*graphmodel.Car, error) {
	// создаем стартовый спан для резолвера
	ctx, span := r.tracer.Start(ctx, "Resolver.CarRegister")
	defer span.End()

	// устанавливаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("car.brand", brand),
		attribute.String("car.model", model),
		attribute.Int("car.year", year),
	)

	// проверяем авторизацию
	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in CarRegisterResolver", "error", err)
		return nil, fmt.Errorf("error in CarRegisterResolver: %w", err)
	}

	span.SetAttributes(
		attribute.String("user.id", userID.String()),
	)

	// получаем пользователя
	user, err := r.userService.GetUserByID(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in CarRegisterResolver", "error", err)
		return nil, fmt.Errorf("error in CarRegisterResolver: %w", err)
	}

	// идем в сервисы для добавления тачки
	car, err := r.autoServices.AddCar(ctx, userID, user.Email, brand, model, year, mileage, lastOilChangeMileage)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in CarRegisterResolver", "error", err, "user_id", userID)
		return nil, fmt.Errorf("error in CarRegisterResolver: %w", err)
	}

	// возвращаем добавленный автомобиль
	return &graphmodel.Car{
		ID:                   car.ID.String(),
		UserId:               car.UserId.String(),
		Brand:                car.Brand,
		Model:                car.Model,
		Year:                 car.Year,
		Mileage:              car.Mileage,
		LastOilChangeMileage: car.LastOilChangeMileage,
	}, nil
}

// OilChange is the resolver for the oilChange field.
func (r *mutationResolver) OilChange(ctx context.Context, carId string, mileage int) (*graphmodel.Car, error) {
	// создаем стартовый спан для резолвера
	ctx, span := r.tracer.Start(ctx, "Resolver.OilChange")
	defer span.End()

	// устанавливаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("car.id", carId),
		attribute.Int("new.mileage", mileage),
	)

	// проверяем авторизацию
	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in OilChangeResolver", "error", err)
		return nil, fmt.Errorf("error in OilChangeResolver: %w", err)
	}

	span.SetAttributes(
		attribute.String("user.id", userID.String()),
	)

	// получаем пользователя
	user, err := r.userService.GetUserByID(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in OilChangeResolver", "error", err)
		return nil, fmt.Errorf("error in OilChangeResolver: %w", err)
	}

	// идем в сервисы для изменения информации по замене масла
	car, err := r.autoServices.OilChange(ctx, carId, userID, user.Email, mileage)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in OilChangeResolver", "error", err, "user_id", userID)
		return nil, fmt.Errorf("error in OilChangeResolver: %w", err)
	}

	// возвращаем обновленную инфу по тачке
	return &graphmodel.Car{
		ID:                   car.ID.String(),
		UserId:               car.UserId.String(),
		Brand:                car.Brand,
		Model:                car.Model,
		Year:                 car.Year,
		Mileage:              car.Mileage,
		LastOilChangeMileage: car.LastOilChangeMileage,
	}, nil
}

// MyCars is the resolver for the myCars field.
func (r *queryResolver) MyCars(ctx context.Context) ([]*graphmodel.Car, error) {
	// создаем стартовый спан для резолвера
	ctx, span := r.tracer.Start(ctx, "Resolver.MyCars")
	defer span.End()

	// проверяем авторизацию
	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in MyCarsResolver", "error", err)
		return nil, fmt.Errorf("error in MyCarsResolver: %w", err)
	}

	// устанавливаем кастомные атрибуты
	span.SetAttributes(attribute.String("user.id", userID.String()))

	// получаем список машин пользователя из сервиса (общая инфа)
	cars, err := r.autoServices.GetUsersCars(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in MyCarsResolver", "error", err, "user_id", userID)
		return nil, fmt.Errorf("error in MyCarsResolver: %w", err)
	}

	// приводим тип
	vehicles := make([]*graphmodel.Car, len(cars))
	for i, car := range cars {
		vehicles[i] = &graphmodel.Car{
			ID:                   car.ID.String(),
			UserId:               car.UserId.String(),
			Brand:                car.Brand,
			Model:                car.Model,
			Year:                 car.Year,
			Mileage:              car.Mileage,
			LastOilChangeMileage: car.LastOilChangeMileage,
		}
	}

	// возвращаем список машин
	return vehicles, nil
}

// MyCar is the resolver for the myCar field.
func (r *queryResolver) MyCar(ctx context.Context, carId string) (*graphmodel.Car, error) {
	// создаем стартовый спан для резолвера
	ctx, span := r.tracer.Start(ctx, "Resolver.MyCar")
	defer span.End()

	// проверяем авторизацию
	userID, err := middleware.RequireAuth(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in MyCarResolver", "error", err)
		return nil, fmt.Errorf("error in MyCarResolver: %w", err)
	}

	// устанавливаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.id", userID.String()),
		attribute.String("car.id", carId),
	)

	// получаем машину пользователя из сервиса (подробная инфа)
	car, err := r.autoServices.GetOneCar(ctx, carId, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		r.logger.Error("Error in MyCarResolver", "error", err, "user_id", userID)
		return nil, fmt.Errorf("error in MyCarResolver: %w", err)
	}

	// возвращаем машину
	return &graphmodel.Car{
		ID:                   car.ID.String(),
		UserId:               car.UserId.String(),
		Brand:                car.Brand,
		Model:                car.Model,
		Year:                 car.Year,
		Mileage:              car.Mileage,
		LastOilChangeMileage: car.LastOilChangeMileage,
	}, nil
}
