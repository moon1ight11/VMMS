package resolver

import (
	"api-gateway/internal/config"
	"api-gateway/internal/delivery/graph/generated"
	"api-gateway/internal/delivery/jwt"
	"api-gateway/internal/domain"
	"api-gateway/pkg/logger"

	"go.opentelemetry.io/otel/trace"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

// структура резолвера
type Resolver struct {
	cfg          *config.Config
	userService  domain.UserUsecaseInterface
	autoServices domain.AutoUsecaseInterface
	jwt          jwt.JWTInterface
	logger       logger.Logger
	tracer       trace.Tracer
}

// конструктор резолвера
func NewResolver(
	cfg *config.Config,
	logger logger.Logger,
	jwt jwt.JWTInterface,
	userService domain.UserUsecaseInterface,
	autoServices domain.AutoUsecaseInterface,
	tracer trace.Tracer,
) *Resolver {
	return &Resolver{
		userService:  userService,
		autoServices: autoServices,
		jwt:          jwt,
		logger:       logger,
		tracer:       tracer,
		cfg:          cfg,
	}
}

// Mutation returns generated.MutationResolver implementation.
func (r *Resolver) Mutation() generated.MutationResolver { return &mutationResolver{r} }

// Query returns generated.QueryResolver implementation.
func (r *Resolver) Query() generated.QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
