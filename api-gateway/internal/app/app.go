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
	"database/sql"
	"fmt"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type Dependencies struct {
	Config          *config.Config
	Logger          logger.Logger
	DB              *sql.DB
	Grpc            *carsrepo.GRPCClient
	UserRepo        *usersrepo.UserRepo
	UserService     *userusecases.UserUsecase
	AutoService     *autousecases.AutoUsecase
	JWTService      *jwt.JWT
	GraphQLResolver *resolver.Resolver
	TracerProvider  *sdktrace.TracerProvider
}

// инициализация зависимостей
func Initialize() (*Dependencies, error) {
	// загружаем конфигурацию
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}

	// инициализируем логгер
	logger, err := logger.NewLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	logger.Info("Logger is started")

	// инициализируем трассировку
	tp, err := tracing.InitTracer(context.Background(), tracing.Config{
		ServiceName:    cfg.ServiceName,
		Environment:    cfg.Environment,
		SampleRate:     cfg.Tracing.SampleRate,
		JaegerEndpoint: fmt.Sprintf("%s:%s", cfg.Tracing.Host, cfg.Tracing.Port),
	})
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	tracer := tp.Tracer(cfg.ServiceName)
	logger.Info("Tracer initialized successfully")

	// инициализируем БД
	db, err := usersrepo.NewStorage(cfg)
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	logger.Info("DataBase init successfull")

	// применяем миграции
	err = db.UpMigrations()
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	logger.Info("Migraitions upped successfull")

	// инициализация grpc
	grpc, err := carsrepo.NewGRPCClient(cfg, logger, tracer)
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	logger.Info("GRPC initialized successful")

	// инициализация репозитория
	userRepo := usersrepo.NewUsersRepo(db, tracer)
	logger.Info("Repo-layer init successfull")

	// инициализация сервисов
	jwtService := jwt.NewJWTManager(cfg)
	userService := userusecases.NewUserUsecase(userRepo, jwtService, tracer)
	autoService := autousecases.NewAutoUsecase(grpc, tracer)
	logger.Info("Service-layer init successfull")

	// инициализация резолвера
	graphQLResolver := resolver.NewResolver(
		cfg,
		logger,
		jwtService,
		userService,
		autoService,
		tracer,
	)
	logger.Info("GraphQl init successfull")

	return &Dependencies{
		Config:          cfg,
		Logger:          logger,
		DB:              db.DB,
		UserRepo:        userRepo,
		Grpc:            grpc,
		UserService:     userService,
		AutoService:     autoService,
		JWTService:      jwtService,
		GraphQLResolver: graphQLResolver,
		TracerProvider:  tp,
	}, nil
}

// закрытие всех зависимостей
func (d *Dependencies) Close() error {
	var errs []error

	// пробуем закрыть бд
	if d.DB != nil {
		if err := d.DB.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	// пробуем закрыть грпс
	if d.Grpc != nil {
		if err := d.Grpc.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	// пробуем закрыть трейсер
	if d.TracerProvider != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := d.TracerProvider.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	// если были ошибки - высвечиваем
	if len(errs) > 0 {
		return fmt.Errorf("errors in closing dependencies: %v", errs)
	}

	d.Logger.Info("Dependencies closed successfully")

	return nil
}
