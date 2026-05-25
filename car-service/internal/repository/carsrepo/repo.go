package carsrepo

import (
	"car-service/internal/repository"

	"go.opentelemetry.io/otel/trace"
)

type CarsRepo struct {
	tracer trace.Tracer
	*repository.DataBase
}

func NewCarsRepo(db *repository.DataBase, tracer trace.Tracer) *CarsRepo {
	return &CarsRepo{
		DataBase: db,
		tracer:   tracer,
	}
}
