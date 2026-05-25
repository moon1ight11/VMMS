package app

import (
	"car-service/internal/config"
	"car-service/internal/delivery/cargrpc"
	"car-service/internal/domain"
	"car-service/internal/repository"
	"car-service/internal/repository/carsrepo"
	"car-service/internal/repository/notificationsrepo"
	"car-service/internal/repository/outboxrepo"
	"car-service/internal/usecases/carsservices"
	"car-service/internal/usecases/outboxservices"
	"car-service/pkg/logger"
	"car-service/pkg/tracing"
	pb "car-service/proto"
	"context"
	"database/sql"
	"fmt"
	"net"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc"
)

type Dependencies struct {
	Logger         logger.Logger
	DB             *sql.DB
	CarsRepo       *carsrepo.CarsRepo
	OutboxRepo     *outboxrepo.OutboxRepo
	CarsService    domain.CarsUsecaseInterface
	OutboxService  *outboxservices.OutboxWorker
	GrpcServer     *grpc.Server
	Listener       net.Listener
	TracerProvider *sdktrace.TracerProvider
}

// инициализация зависимостей
func Initialize(cfg *config.Config) (*Dependencies, error) {
	// инициализируем логгер
	logger, err := logger.NewLogger(cfg)
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	logger.Info("Logger init successfully")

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
	logger.Info("Tracer init successfully")

	// инициализируем БД
	db, err := repository.NewStorage(cfg)
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	logger.Info("DataBase init successfully")

	// применяем миграции
	err = db.UpMigrations()
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	logger.Info("Migraitions upped successfully")

	// инициализация репозитория
	carsRepo := carsrepo.NewCarsRepo(db, tracer)
	outboxRepo := outboxrepo.NewOutboxRepo(db, tracer)
	notificRepo := notificationsrepo.NewNotificationClient(fmt.Sprintf("%s:%s", cfg.Notifications.Host, cfg.Notifications.Port), tracer)
	logger.Info("Repo-layer init successfully")

	// инициализация сервисов
	carsService := carsservices.NewAutoUsecase(carsRepo, outboxRepo, tracer)
	outboxService := outboxservices.NewOutboxWorker(outboxRepo, notificRepo, logger)
	logger.Info("Service-layer init successfully")

	// инициализация grpc
	grpcServer := grpc.NewServer()
	carGrpcServer := cargrpc.NewCarGrpcServer(carsService, logger, tracer)
	pb.RegisterAutoServiceServer(grpcServer, carGrpcServer)
	logger.Info("Server started successfully")

	// запускаем grpc слушателя
	listener, err := net.Listen("tcp", cfg.GRPC.ListenerPort)
	if err != nil {
		return nil, fmt.Errorf("error in AppInit: %w", err)
	}
	logger.Info("Listener started successful", "port", cfg.GRPC.ListenerPort)

	return &Dependencies{
		DB:             db.DB,
		Logger:         logger,
		CarsRepo:       carsRepo,
		CarsService:    carsService,
		OutboxService:  outboxService,
		TracerProvider: tp,
		GrpcServer:     grpcServer,
		Listener:       listener,
	}, nil
}

func (d *Dependencies) Close() error {
	var errs []error

	// пробуем закрыть бд
	if d.DB != nil {
		if err := d.DB.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	// пробуем закрыть трейсер
	if d.TracerProvider != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := d.TracerProvider.Shutdown(shutdownCtx); err != nil {
			errs = append(errs, fmt.Errorf("tracer shutdown: %w", err))
		}
	}

	// если были ошибки - высвечиваем
	if len(errs) > 0 {
		return fmt.Errorf("errors closing dependencies: %v", errs)
	}

	d.Logger.Info("Dependencies closed successfully")

	return nil
}
