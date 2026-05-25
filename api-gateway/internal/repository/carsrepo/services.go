package carsrepo

import (
	pb "api-gateway/proto"
	"context"
	"fmt"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc/metadata"
)

func (c *GRPCClient) AddCar(ctx context.Context, req *pb.AddCarRequest) (*pb.CarResponse, error) {
	// задаем начальный спан для репозитория
	ctx, span := c.tracer.Start(ctx, "GRPCRepo.AddCar")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("user.id", req.UserId),
		attribute.String("car.brand", req.Brand),
		attribute.String("car.model", req.Model),
	)

	// инжектим контекст трассировки
	propagator := propagation.TraceContext{}
	carrier := propagation.MapCarrier{}
	propagator.Inject(ctx, carrier)

	// готовим метаданные для отправки
	md := metadata.New(nil)
	for k, v := range carrier {
		md.Set(strings.ToLower(k), v)
	}

	// создаем контекст с таймаутом
	timeoutctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	timeoutctx = metadata.NewOutgoingContext(timeoutctx, md)

	// отправляем запрос по грпс
	car, err := c.client.AddCar(timeoutctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.Error("Error in AddCarGRPC", "error", err, "userId", req.UserId)
		return nil, fmt.Errorf("error in AddCarGRPC: %w", err)
	}

	span.SetAttributes(attribute.String("car.id", car.Id))
	c.logger.Info("Request AddCar received from grpc", "userId", req.UserId)

	return car, nil
}

func (c *GRPCClient) OilChange(ctx context.Context, req *pb.OilChangeRequest) (*pb.CarResponse, error) {
	// задаем начальный спан для репозитория
	ctx, span := c.tracer.Start(ctx, "GRPCRepo.OilChange")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("car.id", req.CarId),
		attribute.String("user.id", req.UserId),
		attribute.Int("car.mileage", int(req.Mileage)),
	)

	// инжектим контекст трассировки
	propagator := propagation.TraceContext{}
	carrier := propagation.MapCarrier{}
	propagator.Inject(ctx, carrier)

	// готовим метаданные для отправки
	md := metadata.New(nil)
	for k, v := range carrier {
		md.Set(strings.ToLower(k), v)
	}

	// создаем контекст с таймаутом
	timeoutctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	timeoutctx = metadata.NewOutgoingContext(timeoutctx, md)

	// отправляем запрос по грпс
	car, err := c.client.OilChange(timeoutctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.Error("Error in OilChangerGRPC", "error", err, "userId", req.UserId)
		return nil, fmt.Errorf("error in OilChangeGRPC: %w", err)
	}

	c.logger.Info("Request OilChange received from grpc", "userId", req.UserId)

	return car, nil
}

func (c *GRPCClient) GetUsersCars(ctx context.Context, req *pb.GetUsersCarsRequest) (*pb.GetUsersCarsResponse, error) {
	// задаем начальный спан для репозитория
	ctx, span := c.tracer.Start(ctx, "GRPCRepo.GetUsersCars")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(attribute.String("user.id", req.UserId))

	// инжектим контекст трассировки
	propagator := propagation.TraceContext{}
	carrier := propagation.MapCarrier{}
	propagator.Inject(ctx, carrier)

	// готовим метаданные для отправки
	md := metadata.New(nil)
	for k, v := range carrier {
		md.Set(strings.ToLower(k), v)
	}

	// контекст с таймаутом
	timeoutctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	timeoutctx = metadata.NewOutgoingContext(timeoutctx, md)

	// отправляем запрос по грпс
	car, err := c.client.GetUsersCars(timeoutctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.Error("Error in GetUsersCarsGRPC", "error", err, "userId", req.UserId)
		return nil, fmt.Errorf("error in GetUsersCarsGRPC: %w", err)
	}

	span.SetAttributes(attribute.Int("response.cars.count", len(car.Cars)))
	c.logger.Info("Request GetUsersCars received from grpc", "userId", req.UserId)

	return car, nil
}

func (c *GRPCClient) GetOneCar(ctx context.Context, req *pb.GetOneCarRequest) (*pb.CarResponse, error) {
	// задаем начальный спан для репозитория
	ctx, span := c.tracer.Start(ctx, "GRPCRepo.GetOneCar")
	defer span.End()

	// задаем кастомные атрибуты
	span.SetAttributes(
		attribute.String("car.id", req.CarId),
		attribute.String("user.id", req.UserId),
	)

	// инжектим контекст трассировки
	propagator := propagation.TraceContext{}
	carrier := propagation.MapCarrier{}
	propagator.Inject(ctx, carrier)

	// готовим метаданные для отправки
	md := metadata.New(nil)
	for k, v := range carrier {
		md.Set(strings.ToLower(k), v)
	}

	// контекст с таймаутом
	timeoutctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	timeoutctx = metadata.NewOutgoingContext(timeoutctx, md)

	// отправляем запрос по грпс
	car, err := c.client.GetOneCar(timeoutctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		c.logger.Error("Error in GetOneCarGRPC", "error", err, "userId", req.UserId)
		return nil, fmt.Errorf("error in GetOneCarGRPC: %w", err)
	}

	c.logger.Info("Request GetOneCar received from grpc", "userId", req.UserId)

	return car, nil
}
