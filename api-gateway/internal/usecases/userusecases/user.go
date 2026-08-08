package userusecases

import (
	"api-gateway/internal/delivery/jwt"
	"api-gateway/internal/domain"

	"go.opentelemetry.io/otel/trace"
)

type UserUsecase struct {
	userRepo domain.UserRepository
	jwt      jwt.JWTInterface
	tracer   trace.Tracer
}

func NewUserUsecase(userRepo domain.UserRepository, jwt jwt.JWTInterface, tracer trace.Tracer) *UserUsecase {
	return &UserUsecase{
		userRepo: userRepo,
		jwt:      jwt,
		tracer:   tracer,
	}
}
