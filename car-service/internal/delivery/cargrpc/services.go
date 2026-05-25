package cargrpc

import (
	pb "car-service/proto"
	"context"
	"strings"

	"github.com/google/uuid"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// реализация метода добавления автомобиля
func (s *CarGrpcServer) AddCar(ctx context.Context, req *pb.AddCarRequest) (*pb.CarResponse, error) {
	// извлекаем и приводим в правильное состояние трейс-контекста
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		carrier := propagation.MapCarrier{}
		for k, v := range md {
			carrier[strings.ToLower(k)] = v[0]
		}

		propagator := propagation.TraceContext{}
		ctx = propagator.Extract(ctx, carrier)
	}

	// создаем начальный спан для слоя доставки
	ctx, span := s.tracer.Start(ctx, "GRPCServ.AddCar")
	defer span.End()

	// логируем, что запрос пришел
	s.logger.Info("Received AddCar request", "userId", req.UserId)

	// переводим id в правильный формат
	userIdUUid, err := uuid.Parse(req.UserId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in AddCarGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.InvalidArgument, "error in AddCarGrpc: %v", err)
	}

	// отправляем данные в сервис, получаем обратно машину
	car, err := s.carService.AddCar(
		ctx,
		userIdUUid,
		req.UserEmail,
		req.Brand, req.Model,
		int(req.Year),
		int(req.Mileage),
		int(req.LastOilChange),
	)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in AddCarGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.Internal, "error in AddCarGrpc: %v", err)
	}

	// логируем что машина добавлена
	s.logger.Info("Car added successful", "carId", car.Id.String())

	// возвращаем ответ
	return &pb.CarResponse{
		Id:            car.Id.String(),
		UserId:        car.UserId.String(),
		Brand:         car.Brand,
		Model:         car.Model,
		Year:          int32(car.Year),
		Mileage:       int32(car.Mileage),
		LastOilChange: int32(car.LastOilChangeMileage),
	}, nil
}

// реализация метода получения одной машины
func (s *CarGrpcServer) GetOneCar(ctx context.Context, req *pb.GetOneCarRequest) (*pb.CarResponse, error) {
	// извлекаем и приводим в правильное состояние трейс-контекста
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		carrier := propagation.MapCarrier{}
		for k, v := range md {
			carrier[strings.ToLower(k)] = v[0]
		}

		propagator := propagation.TraceContext{}
		ctx = propagator.Extract(ctx, carrier)
	}

	// создаем начальный спан для слоя доставки
	ctx, span := s.tracer.Start(ctx, "GRPCServ.GetOneCar")
	defer span.End()

	// логируем, что запрос пришел
	s.logger.Info("Received GetOneCar request", "userId", req.UserId)

	// переводим id в правильный формат
	userIdUUid, err := uuid.Parse(req.UserId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in GetOneCarGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.InvalidArgument, "error in GetOneCarGrpc: %v", err)
	}
	carIdUUid, err := uuid.Parse(req.CarId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in GetOneCarGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.InvalidArgument, "error in GetOneCarGrpc: %v", err)
	}

	// идем в сервис за машиной
	car, err := s.carService.GetOneCar(ctx, userIdUUid, carIdUUid)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in GetOneCarGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.Internal, "error in GetOneCarGrpc: %v", err)
	}

	// возвращаем ответ
	return &pb.CarResponse{
		Id:            car.Id.String(),
		UserId:        car.UserId.String(),
		Brand:         car.Brand,
		Model:         car.Model,
		Year:          int32(car.Year),
		Mileage:       int32(car.Mileage),
		LastOilChange: int32(car.LastOilChangeMileage),
	}, nil
}

// реализация метода получения всех машин пользователя
func (s *CarGrpcServer) GetUsersCars(ctx context.Context, req *pb.GetUsersCarsRequest) (*pb.GetUsersCarsResponse, error) {
	// извлекаем и приводим в правильное состояние трейс-контекста
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		carrier := propagation.MapCarrier{}
		for k, v := range md {
			carrier[strings.ToLower(k)] = v[0]
		}

		propagator := propagation.TraceContext{}
		ctx = propagator.Extract(ctx, carrier)
	}

	// создаем начальный спан для слоя доставки
	ctx, span := s.tracer.Start(ctx, "GRPCServ.GetUsersCars")
	defer span.End()

	// логируем, что запрос пришел
	s.logger.Info("Received GetUsersCars request", "userId", req.UserId)

	// переводим id в правильный формат
	userIdUUid, err := uuid.Parse(req.UserId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in GetUsersCarsGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.InvalidArgument, "error in GetUsersCarsGrpc: %v", err)
	}

	// идем в сервис за машинами
	cars, err := s.carService.GetUsersCars(ctx, userIdUUid)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in GetUsersCarsGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.Internal, "error in GetUsersCarsGrpc: %v", err)
	}

	// конвертируем модель
	response := &pb.GetUsersCarsResponse{
		Cars: make([]*pb.CarResponse, 0, len(cars)),
	}
	for _, car := range cars {
		response.Cars = append(response.Cars, &pb.CarResponse{
			Id:            car.Id.String(),
			UserId:        car.UserId.String(),
			Brand:         car.Brand,
			Model:         car.Model,
			Year:          int32(car.Year),
			Mileage:       int32(car.Mileage),
			LastOilChange: int32(car.LastOilChangeMileage),
		})
	}

	return response, nil
}

// реализация метода для замены масла
func (s *CarGrpcServer) OilChange(ctx context.Context, req *pb.OilChangeRequest) (*pb.CarResponse, error) {
	// извлекаем и приводим в правильное состояние трейс-контекста
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		carrier := propagation.MapCarrier{}
		for k, v := range md {
			carrier[strings.ToLower(k)] = v[0]
		}

		propagator := propagation.TraceContext{}
		ctx = propagator.Extract(ctx, carrier)
	}

	// создаем начальный спан для слоя доставки
	ctx, span := s.tracer.Start(ctx, "GRPCServ.OilChange")
	defer span.End()

	// логируем, что запрос пришел
	s.logger.Info("Received OilChange request", "userId", req.UserId)

	// переводим id в правильный формат
	userIdUUid, err := uuid.Parse(req.UserId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in OilChangeGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.InvalidArgument, "error in OilChangeGrpc: %v", err)
	}
	carIdUUid, err := uuid.Parse(req.CarId)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in OilChangeGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.InvalidArgument, "error in OilChangeGrpc: %v", err)
	}

	// передаем запрос в сервисы
	car, err := s.carService.UpdateLastOilChange(ctx, userIdUUid, carIdUUid, req.UserEmail, int(req.Mileage))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		s.logger.Error("Error in OilChangeGrpc",
			"userId", req.UserId,
			"error", err)
		return nil, status.Errorf(codes.Internal, "error in OilChangeGrpc: %v", err)
	}

	// логируем, что пробег изменился успешно
	s.logger.Info("Oil changed successful", "carId", car.Id.String())

	// возвращаем машину
	return &pb.CarResponse{
		Id:            car.Id.String(),
		UserId:        car.UserId.String(),
		Brand:         car.Brand,
		Model:         car.Model,
		Year:          int32(car.Year),
		Mileage:       int32(car.Mileage),
		LastOilChange: int32(car.LastOilChangeMileage),
	}, nil
}
