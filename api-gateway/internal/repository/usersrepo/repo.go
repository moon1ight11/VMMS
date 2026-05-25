package usersrepo

import "go.opentelemetry.io/otel/trace"

type UserRepo struct {
	tracer trace.Tracer
	*DataBase
}

func NewUsersRepo(db *DataBase, tracer trace.Tracer) *UserRepo {
	return &UserRepo{
		DataBase: db,
		tracer:   tracer,
	}
}
