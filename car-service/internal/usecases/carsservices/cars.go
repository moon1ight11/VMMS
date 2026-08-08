package carsservices

import (
	"car-service/internal/domain"

	"go.opentelemetry.io/otel/trace"
)

type AutoUsecase struct {
	carsRepo   domain.CarsRepository
	outboxRepo domain.OutboxRepository
	tracer     trace.Tracer
}

func NewAutoUsecase(
	carsRepo domain.CarsRepository,
	outboxRepo domain.OutboxRepository,
	tracer trace.Tracer,
) *AutoUsecase {
	return &AutoUsecase{
		carsRepo:   carsRepo,
		outboxRepo: outboxRepo,
		tracer:     tracer,
	}
}
