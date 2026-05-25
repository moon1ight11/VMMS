package autousecases

import (
	"api-gateway/internal/repository/carsrepo"

	"go.opentelemetry.io/otel/trace"
)

type AutoUsecase struct {
	grpcClient *carsrepo.GRPCClient
	tracer     trace.Tracer
}

func NewAutoUsecase(grpcClient *carsrepo.GRPCClient, tracer trace.Tracer) *AutoUsecase {
	return &AutoUsecase{
		grpcClient: grpcClient,
		tracer:     tracer,
	}
}
