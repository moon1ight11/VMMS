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
	"errors"
	"fmt"
	"net"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc"
)

type dependencies struct {
	Logger         logger.Logger
	CarsService    domain.CarsUsecaseInterface
	OutboxService  *outboxservices.OutboxWorker
	GrpcServer     *grpc.Server
	Listener       net.Listener
	TracerProvider *sdktrace.TracerProvider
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

	db, err := repository.NewStorage(cfg)
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	log.Info("Database initialized")

	if err := db.UpMigrations(); err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	log.Info("Migrations applied")

	carsRepo := carsrepo.NewCarsRepo(db, tracer)
	outboxRepo := outboxrepo.NewOutboxRepo(db, tracer)
	notificRepo := notificationsrepo.NewNotificationClient(
		fmt.Sprintf("%s:%s", cfg.Notifications.Host, cfg.Notifications.Port),
		tracer,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := notificRepo.HealthCheck(ctx); err != nil {
		log.Warn("Notification service health check failed", "error", err)
	} else {
		log.Info("Notification service is healthy")
	}

	log.Info("Repositories initialized")

	carsService := carsservices.NewAutoUsecase(carsRepo, outboxRepo, tracer)
	outboxService := outboxservices.NewOutboxWorker(outboxRepo, notificRepo, log)
	log.Info("Services initialized")

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	carGrpcServer := cargrpc.NewCarGrpcServer(carsService, log, tracer)
	pb.RegisterAutoServiceServer(grpcServer, carGrpcServer)
	log.Info("gRPC server registered")

	listener, err := net.Listen("tcp", cfg.GRPC.ListenerPort)
	if err != nil {
		return nil, fmt.Errorf("app.Initialize: %w", err)
	}
	log.Info("Listener started", "port", cfg.GRPC.ListenerPort)

	return &dependencies{
		Logger:         log,
		CarsService:    carsService,
		OutboxService:  outboxService,
		TracerProvider: tp,
		GrpcServer:     grpcServer,
		Listener:       listener,
	}, nil
}

func (d *dependencies) Close() error {
	var errs []error

	if d.TracerProvider != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := d.TracerProvider.Shutdown(shutdownCtx); err != nil {
			errs = append(errs, fmt.Errorf("tracer shutdown: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("app.Close: %w", errors.Join(errs...))
	}

	d.Logger.Info("Dependencies closed")
	return nil
}
