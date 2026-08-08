package carsrepo

import (
	"car-service/internal/repository"
	"context"
	"database/sql"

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

func (r *CarsRepo) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return r.DB.BeginTx(ctx, opts)
}
