package carsrepo

import (
	"api-gateway/internal/domain"
	"context"
	"fmt"
	"time"

	pb "api-gateway/proto"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

func (c *GRPCClient) AddCar(
	ctx context.Context,
	userID uuid.UUID,
	userEmail, brand, model string,
	year, mileage, lastOilChange int,
) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "repo.GRPC.AddCar")
	defer span.End()

	span.SetAttributes(
		attribute.String("user.id", userID.String()),
		attribute.String("car.brand", brand),
		attribute.String("car.model", model),
	)

	req := &pb.AddCarRequest{
		UserId:        userID.String(),
		UserEmail:     userEmail,
		Brand:         brand,
		Model:         model,
		Year:          int32(year),
		Mileage:       int32(mileage),
		LastOilChange: int32(lastOilChange),
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := c.client.AddCar(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.Error("Failed to add car via gRPC", "userID", userID, "error", err)
		return nil, fmt.Errorf("repo.GRPC.AddCar: %w", err)
	}

	span.SetAttributes(attribute.String("car.id", resp.Id))
	c.logger.Info("Car added via gRPC", "userID", userID)

	car, err := convertToDomain(resp)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.GRPC.AddCar: %w", err)
	}

	return car, nil
}

func (c *GRPCClient) OilChange(
	ctx context.Context,
	carID string,
	userID uuid.UUID,
	userEmail string,
	mileage int,
) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "repo.GRPC.OilChange")
	defer span.End()

	span.SetAttributes(
		attribute.String("car.id", carID),
		attribute.String("user.id", userID.String()),
		attribute.Int("car.mileage", mileage),
	)

	req := &pb.OilChangeRequest{
		CarId:     carID,
		UserId:    userID.String(),
		UserEmail: userEmail,
		Mileage:   int32(mileage),
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := c.client.OilChange(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.Error("Failed to update oil change via gRPC", "userID", userID, "carID", carID, "error", err)
		return nil, fmt.Errorf("repo.GRPC.OilChange: %w", err)
	}

	c.logger.Info("Oil change completed via gRPC", "userID", userID, "carID", carID)

	car, err := convertToDomain(resp)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.GRPC.OilChange: %w", err)
	}

	return car, nil
}

func (c *GRPCClient) GetUsersCars(ctx context.Context, userID uuid.UUID) ([]*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "repo.GRPC.GetUsersCars")
	defer span.End()

	span.SetAttributes(attribute.String("user.id", userID.String()))

	req := &pb.GetUsersCarsRequest{
		UserId: userID.String(),
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := c.client.GetUsersCars(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.Error("Failed to get user cars via gRPC", "userID", userID, "error", err)
		return nil, fmt.Errorf("repo.GRPC.GetUsersCars: %w", err)
	}

	span.SetAttributes(attribute.Int("response.cars.count", len(resp.Cars)))
	c.logger.Info("User cars retrieved via gRPC", "userID", userID)

	cars := make([]*domain.Car, len(resp.Cars))
	for i, pbCar := range resp.Cars {
		cars[i], err = convertToDomain(pbCar)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			return nil, fmt.Errorf("repo.GRPC.GetUsersCars: %w", err)
		}
	}

	return cars, nil
}

func (c *GRPCClient) GetOneCar(ctx context.Context, carID string, userID uuid.UUID) (*domain.Car, error) {
	ctx, span := c.tracer.Start(ctx, "repo.GRPC.GetOneCar")
	defer span.End()

	span.SetAttributes(
		attribute.String("car.id", carID),
		attribute.String("user.id", userID.String()),
	)

	req := &pb.GetOneCarRequest{
		CarId:  carID,
		UserId: userID.String(),
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := c.client.GetOneCar(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.Error("Failed to get car via gRPC", "userID", userID, "carID", carID, "error", err)
		return nil, fmt.Errorf("repo.GRPC.GetOneCar: %w", err)
	}

	c.logger.Info("Car retrieved via gRPC", "userID", userID, "carID", carID)

	car, err := convertToDomain(resp)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("repo.GRPC.GetOneCar: %w", err)
	}

	return car, nil
}

func convertToDomain(pb *pb.CarResponse) (*domain.Car, error) {
	id, err := uuid.Parse(pb.Id)
	if err != nil {
		return nil, fmt.Errorf("invalid car id: %w", err)
	}
	userID, err := uuid.Parse(pb.UserId)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}

	return &domain.Car{
		ID:                   id,
		UserID:               userID,
		Brand:                pb.Brand,
		Model:                pb.Model,
		Year:                 int(pb.Year),
		Mileage:              int(pb.Mileage),
		LastOilChangeMileage: int(pb.LastOilChange),
	}, nil
}
