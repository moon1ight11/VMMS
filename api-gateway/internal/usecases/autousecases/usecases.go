package autousecases

import (
	"api-gateway/internal/domain"
	pb "api-gateway/proto"
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func (c *AutoUsecase) AddCar(
	ctx context.Context,
	userId uuid.UUID,
	userEmail string,
	brand, model string,
	year, mileage, lastoilchange int,
) (*domain.Car, error) {
	// задаем начальный спан для юзкейса
	ctx, span := c.tracer.Start(ctx, "Usecase.AddCar")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.id", userId.String()),
		attribute.String("user.email", userEmail),
		attribute.String("car.brand", brand),
		attribute.String("car.model", model),
	)

	// моделируем запрос
	req := &pb.AddCarRequest{
		UserId:        userId.String(),
		UserEmail:     userEmail,
		Brand:         brand,
		Model:         model,
		Year:          int32(year),
		Mileage:       int32(mileage),
		LastOilChange: int32(lastoilchange),
	}

	// отправляем запрос в профильный микросервис
	resp, err := c.grpcClient.AddCar(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in AddCarUsecase: %w", err)
	}

	car, err := c.convertToModel(resp)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in AddCarUsecase: %w", err)
	}

	// возвращаем конвертированную модель
	return car, nil
}

func (c *AutoUsecase) OilChange(ctx context.Context, carId string, userId uuid.UUID, userEmail string, mileage int) (*domain.Car, error) {
	// задаем начальный спан для юзкейса
	ctx, span := c.tracer.Start(ctx, "Usecase.OilChange")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("car.id", carId),
		attribute.String("user.id", userId.String()),
		attribute.Int("new.mileage", mileage),
	)

	// моделируем запрос
	req := &pb.OilChangeRequest{
		CarId:     carId,
		UserId:    userId.String(),
		UserEmail: userEmail,
		Mileage:   int32(mileage),
	}

	// отправляем запрос в профильный микросервис
	resp, err := c.grpcClient.OilChange(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in OilChangeUsecase: %w", err)
	}

	car, err := c.convertToModel(resp)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in OilChangeUsecase: %w", err)
	}

	// возвращаем конвертированную модель
	return car, nil
}

func (c *AutoUsecase) GetUsersCars(ctx context.Context, userId uuid.UUID) ([]*domain.Car, error) {
	// задаем начальный спан для юзкейса
	ctx, span := c.tracer.Start(ctx, "Usecase.GetUsersCars")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(attribute.String("user.id", userId.String()))

	// моделируем запрос
	req := &pb.GetUsersCarsRequest{
		UserId: userId.String(),
	}

	// отправляем запрос в профильный микросервис
	resp, err := c.grpcClient.GetUsersCars(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetUsersCarsUsecase: %w", err)
	}

	// создаем список машин
	cars := make([]*domain.Car, len(resp.Cars))
	for i, car := range resp.Cars {
		cars[i], err = c.convertToModel(car)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return nil, fmt.Errorf("error in GetUsersCarsUsecase: %w", err)
		}
	}

	span.SetAttributes(attribute.Int("cars.count", len(cars)))

	// возвращаем конвертированную модель
	return cars, nil
}

func (c *AutoUsecase) GetOneCar(ctx context.Context, carId string, userId uuid.UUID) (*domain.Car, error) {
	// задаем начальный спан для юзкейса
	ctx, span := c.tracer.Start(ctx, "Usecase.GetOneCar")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("car.id", carId),
		attribute.String("user.id", userId.String()),
	)

	// моделируем запрос
	req := &pb.GetOneCarRequest{
		CarId:  carId,
		UserId: userId.String(),
	}

	// отправляем запрос в профильный микросервис
	resp, err := c.grpcClient.GetOneCar(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetOneCarUsecase: %w", err)
	}

	car, err := c.convertToModel(resp)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("error in GetOneCarUsecase: %w", err)
	}

	// возвращаем конвертированную модель
	return car, nil
}

// хэлпер для конвертации моделей из грпс в нашу местную
func (c *AutoUsecase) convertToModel(pb *pb.CarResponse) (*domain.Car, error) {
	carId, err := uuid.Parse(pb.Id)
	if err != nil {
		return nil, err
	}
	userId, err := uuid.Parse(pb.UserId)
	if err != nil {
		return nil, err
	}

	return &domain.Car{
		ID:                   carId,
		UserId:               userId,
		Brand:                pb.Brand,
		Model:                pb.Model,
		Year:                 int(pb.Year),
		Mileage:              int(pb.Mileage),
		LastOilChangeMileage: int(pb.LastOilChange),
	}, nil
}
