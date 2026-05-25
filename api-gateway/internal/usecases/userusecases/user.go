package userusecases

import (
	"api-gateway/internal/delivery/jwt"
	"api-gateway/internal/repository/usersrepo"

	"go.opentelemetry.io/otel/trace"
)

type UserUsecase struct {
	userRepo *usersrepo.UserRepo
	jwt      jwt.JWTInterface
	tracer   trace.Tracer
}

func NewUserUsecase(userRepo *usersrepo.UserRepo, jwt jwt.JWTInterface, tracer trace.Tracer) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
		jwt:      jwt,
		tracer:   tracer,
	}
}
