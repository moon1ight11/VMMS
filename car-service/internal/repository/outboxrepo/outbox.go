package outboxrepo

import (
	"car-service/internal/repository"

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
