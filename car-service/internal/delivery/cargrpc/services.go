package cargrpc

import (
	pb "car-service/proto"
	"context"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/codes"
	gcodes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *CarGrpcServer) AddCar(ctx context.Context, req *pb.AddCarRequest) (*pb.CarResponse, error) {
	ctx, span := s.tracer.Start(ctx, "grpc.Cars.AddCar")
	defer span.End()

	s.logger.Info("Received AddCar request", "userID", req.UserId)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		s.logger.Error("Invalid userID in AddCar", "userID", req.UserId, "error", err)
		return nil, status.Errorf(gcodes.InvalidArgument, "invalid user_id")
	}

	car, err := s.carService.AddCar(
		ctx,
		userID,
		req.UserEmail,
		req.Brand, req.Model,
		int(req.Year),
		int(req.Mileage),
		int(req.LastOilChange),
	)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		s.logger.Error("Failed to add car", "userID", req.UserId, "error", err)
		return nil, status.Errorf(gcodes.Internal, "failed to add car")
	}

	s.logger.Info("Car added successfully", "carID", car.ID.String())

	return &pb.CarResponse{
		Id:            car.ID.String(),
		UserId:        car.UserID.String(),
		Brand:         car.Brand,
		Model:         car.Model,
		Year:          int32(car.Year),
		Mileage:       int32(car.Mileage),
		LastOilChange: int32(car.LastOilChangeMileage),
	}, nil
}

func (s *CarGrpcServer) GetOneCar(ctx context.Context, req *pb.GetOneCarRequest) (*pb.CarResponse, error) {
	ctx, span := s.tracer.Start(ctx, "grpc.Cars.GetOneCar")
	defer span.End()

	s.logger.Info("Received GetOneCar request", "userID", req.UserId)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		s.logger.Error("Invalid userID in GetOneCar", "userID", req.UserId, "error", err)
		return nil, status.Errorf(gcodes.InvalidArgument, "invalid user_id")
	}
	carID, err := uuid.Parse(req.CarId)
	if err != nil {
		s.logger.Error("Invalid carID in GetOneCar", "carID", req.CarId, "error", err)
		return nil, status.Errorf(gcodes.InvalidArgument, "invalid car_id")
	}

	car, err := s.carService.GetOneCar(ctx, userID, carID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		s.logger.Error("Failed to get car", "userID", req.UserId, "carID", req.CarId, "error", err)
		return nil, status.Errorf(gcodes.Internal, "failed to get car")
	}

	return &pb.CarResponse{
		Id:            car.ID.String(),
		UserId:        car.UserID.String(),
		Brand:         car.Brand,
		Model:         car.Model,
		Year:          int32(car.Year),
		Mileage:       int32(car.Mileage),
		LastOilChange: int32(car.LastOilChangeMileage),
	}, nil
}

func (s *CarGrpcServer) GetUsersCars(ctx context.Context, req *pb.GetUsersCarsRequest) (*pb.GetUsersCarsResponse, error) {
	ctx, span := s.tracer.Start(ctx, "grpc.Cars.GetUsersCars")
	defer span.End()

	s.logger.Info("Received GetUsersCars request", "userID", req.UserId)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		s.logger.Error("Invalid userID in GetUsersCars", "userID", req.UserId, "error", err)
		return nil, status.Errorf(gcodes.InvalidArgument, "invalid user_id")
	}

	cars, err := s.carService.GetUsersCars(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		s.logger.Error("Failed to get user cars", "userID", req.UserId, "error", err)
		return nil, status.Errorf(gcodes.Internal, "failed to get user cars")
	}

	response := &pb.GetUsersCarsResponse{
		Cars: make([]*pb.CarResponse, 0, len(cars)),
	}
	for _, car := range cars {
		response.Cars = append(response.Cars, &pb.CarResponse{
			Id:            car.ID.String(),
			UserId:        car.UserID.String(),
			Brand:         car.Brand,
			Model:         car.Model,
			Year:          int32(car.Year),
			Mileage:       int32(car.Mileage),
			LastOilChange: int32(car.LastOilChangeMileage),
		})
	}

	return response, nil
}

func (s *CarGrpcServer) OilChange(ctx context.Context, req *pb.OilChangeRequest) (*pb.CarResponse, error) {
	ctx, span := s.tracer.Start(ctx, "grpc.Cars.OilChange")
	defer span.End()

	s.logger.Info("Received OilChange request", "userID", req.UserId)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		s.logger.Error("Invalid userID in OilChange", "userID", req.UserId, "error", err)
		return nil, status.Errorf(gcodes.InvalidArgument, "invalid user_id")
	}
	carID, err := uuid.Parse(req.CarId)
	if err != nil {
		s.logger.Error("Invalid carID in OilChange", "carID", req.CarId, "error", err)
		return nil, status.Errorf(gcodes.InvalidArgument, "invalid car_id")
	}

	car, err := s.carService.UpdateLastOilChange(ctx, userID, carID, req.UserEmail, int(req.Mileage))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		s.logger.Error("Failed to update oil change", "userID", req.UserId, "carID", req.CarId, "error", err)
		return nil, status.Errorf(gcodes.Internal, "failed to update oil change")
	}

	s.logger.Info("Oil change completed successfully", "carID", car.ID.String())

	return &pb.CarResponse{
		Id:            car.ID.String(),
		UserId:        car.UserID.String(),
		Brand:         car.Brand,
		Model:         car.Model,
		Year:          int32(car.Year),
		Mileage:       int32(car.Mileage),
		LastOilChange: int32(car.LastOilChangeMileage),
	}, nil
}
