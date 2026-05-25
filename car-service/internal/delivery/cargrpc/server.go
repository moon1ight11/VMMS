package cargrpc

import (
	"car-service/internal/domain"
	"car-service/pkg/logger"
	pb "car-service/proto"

	"go.opentelemetry.io/otel/trace"
)

type CarGrpcServer struct {
	pb.UnimplementedAutoServiceServer
	carService domain.CarsUsecaseInterface
	logger     logger.Logger
	tracer     trace.Tracer
}

func NewCarGrpcServer(
	carService domain.CarsUsecaseInterface,
	logger logger.Logger,
	tracer trace.Tracer,
) *CarGrpcServer {
	return &CarGrpcServer{
		carService: carService,
		logger:     logger,
		tracer:     tracer,
	}
}
