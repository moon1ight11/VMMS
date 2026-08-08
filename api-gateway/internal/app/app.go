package app

import (
	"api-gateway/internal/config"
	"api-gateway/internal/delivery/graph/resolver"
	"api-gateway/internal/delivery/jwt"
	"api-gateway/internal/repository/carsrepo"
	"api-gateway/internal/repository/usersrepo"
	"api-gateway/internal/usecases/autousecases"
	"api-gateway/internal/usecases/userusecases"
	"api-gateway/pkg/logger"
	"api-gateway/pkg/tracing"
	"context"
	"errors"
	"fmt"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type dependencies struct {
	Config          *config.Config
	Logger          logger.Logger
	DB              *usersrepo.DataBase
	Grpc            *carsrepo.GRPCClient
	JWTService      *jwt.JWT
	GraphQLResolver *resolver.Resolver
	TracerProvider  *sdktrace.TracerProvider
}

func Initialize(cfg *config.Config) (*dependencies, error) {
	log, err := logger.NewLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	log.Info("Logger initialized")

	tp, err := tracing.InitTracer(context.Background(), tracing.Config{
		ServiceName:    cfg.ServiceName,
		Environment:    cfg.Environment,
		SampleRate:     cfg.Tracing.SampleRate,
		JaegerEndpoint: fmt.Sprintf("%s:%s", cfg.Tracing.Host, cfg.Tracing.Port),
	})
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	tracer := tp.Tracer(cfg.ServiceName)
	log.Info("Tracer initialized")

	db, err := usersrepo.NewStorage(cfg)
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	log.Info("Database initialized")

	if err := db.UpMigrations(); err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	log.Info("Migrations applied")

	grpcClient, err := carsrepo.NewGRPCClient(cfg, log, tracer)
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	log.Info("gRPC client initialized")

	userRepo := usersrepo.NewUsersRepo(db, tracer)
	log.Info("Repositories initialized")

	jwtService := jwt.NewJWTManager(cfg)
	userService := userusecases.NewUserUsecase(userRepo, jwtService, tracer)
	autoService := autousecases.NewAutoUsecase(grpcClient, tracer)
	log.Info("Services initialized")

	graphQLResolver := resolver.NewResolver(
		cfg,
		log,
		jwtService,
		userService,
		autoService,
		tracer,
	)
	log.Info("GraphQL resolver initialized")

	return &dependencies{
		Config:          cfg,
		Logger:          log,
		DB:              db,
		Grpc:            grpcClient,
		JWTService:      jwtService,
		GraphQLResolver: graphQLResolver,
		TracerProvider:  tp,
	}, nil
}

func (d *dependencies) Close() error {
	var errs []error

	if d.DB != nil {
		if err := d.DB.Close(); err != nil {
			errs = append(errs, fmt.Errorf("db close: %w", err))
		}
	}

	if d.Grpc != nil {
		if err := d.Grpc.Close(); err != nil {
			errs = append(errs, fmt.Errorf("grpc close: %w", err))
		}
	}

	if d.TracerProvider != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := d.TracerProvider.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("tracer shutdown: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("app.Close: %w", errors.Join(errs...))
	}

	d.Logger.Info("Dependencies closed")
	return nil
}
