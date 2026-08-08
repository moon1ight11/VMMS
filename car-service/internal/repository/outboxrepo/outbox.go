package outboxrepo

import (
	"car-service/internal/repository"
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/trace"
)

type OutboxRepo struct {
	tracer trace.Tracer
	*repository.DataBase
}

func NewOutboxRepo(db *repository.DataBase, tracer trace.Tracer) *OutboxRepo {
	return &OutboxRepo{
		DataBase: db,
		tracer:   tracer,
	}
}

func (r *OutboxRepo) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return r.DB.BeginTx(ctx, opts)
}
