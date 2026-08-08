package autousecases

import (
	"api-gateway/internal/domain"

	"go.opentelemetry.io/otel/trace"
)

type AutoUsecase struct {
	autoRepo domain.AutoRepository
	tracer   trace.Tracer
}

func NewAutoUsecase(autoRepo domain.AutoRepository, tracer trace.Tracer) *AutoUsecase {
	return &AutoUsecase{
		autoRepo: autoRepo,
		tracer:   tracer,
	}
}
