package carsservices

import (
	"car-service/internal/repository/carsrepo"
	"car-service/internal/repository/outboxrepo"

	"go.opentelemetry.io/otel/trace"
)

type AutoUsecase struct {
	carsRepo    *carsrepo.CarsRepo
	outboxrepo  *outboxrepo.OutboxRepo
	tracer      trace.Tracer
}

func NewAutoUsecase(
	carsRepo *carsrepo.CarsRepo,
	outboxrepo *outboxrepo.OutboxRepo,
	tracer trace.Tracer,
) *AutoUsecase {
	return &AutoUsecase{
		carsRepo:    carsRepo,
		outboxrepo:  outboxrepo,
		tracer:      tracer,
	}
}
