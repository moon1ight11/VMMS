package server

import (
	"api-gateway/internal/config"
	"api-gateway/internal/delivery/graph/generated"
	"api-gateway/internal/delivery/jwt"
	"api-gateway/internal/delivery/middleware"
	"api-gateway/pkg/logger"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type Server struct {
	cfg            *config.Config
	logger         logger.Logger
	router         *http.ServeMux
	handlers       map[string]http.Handler
	tracerProvider *sdktrace.TracerProvider
	tracer         trace.Tracer
}

func NewServer(cfg *config.Config, logger logger.Logger, tp *sdktrace.TracerProvider) *Server {
	return &Server{
		cfg:            cfg,
		router:         http.NewServeMux(),
		logger:         logger,
		handlers:       make(map[string]http.Handler),
		tracerProvider: tp,
		tracer:         tp.Tracer(cfg.ServiceName),
	}
}

func (s *Server) RegisterGraphQL(resolver generated.ResolverRoot, jwtService jwt.JWTInterface) {
	// инициализируем сервер
	srv := handler.NewDefaultServer(
		generated.NewExecutableSchema(
			generated.Config{Resolvers: resolver},
		),
	)

	// применяем мидлвары
	var finalHandler http.Handler = srv

	finalHandler = middleware.CorsMiddleware(finalHandler)
	finalHandler = middleware.TracingMiddleware(s.tracer)(finalHandler)
	finalHandler = middleware.ResponseWriterMiddleware(finalHandler)
	finalHandler = middleware.AuthMiddleware(jwtService, s.cfg)(finalHandler)

	// определяем ручки
	s.handlers["/query"] = finalHandler
	s.handlers["/playground"] = playground.Handler("GraphQL playground", "/query")
}

func (s *Server) setupRoutes() {
	// устанавливаем роуты
	for path, handler := range s.handlers {
		s.router.Handle(path, handler)
	}
}

func (s *Server) Start() error {
	// устанавливаем роуты
	s.setupRoutes()

	// инициализируем сервер
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", s.cfg.Server.Host, s.cfg.Server.Port),
		Handler:      s.router,
		ReadTimeout:  s.cfg.Server.ReadTimeout,
		WriteTimeout: s.cfg.Server.WriteTimeout,
		IdleTimeout:  s.cfg.Server.IdleTimeout,
	}

	// регистрируем сигналы завершения
	done := make(chan bool, 1)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// запуск горутины с ожиданием сигнала завершения
	go func() {
		// получаем сигнал
		<-quit
		s.logger.Info("Server is shutting down")

		// контекст с большим таймаутом чтобы все успело закрыться
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// делаем шатдаун
		if err := server.Shutdown(ctx); err != nil {
			s.logger.Error("Could not gracefully shutdown the server", "error", err)
		}

		// закрываем канал - обозначаем, что шатдаун случился
		close(done)
	}()

	// запускаем сервер
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("error in StartServer: %w", err)
	}
	s.logger.Info("Server starting successfull")

	// если пришел сигнал, что был шатдаун - рапортуем, что все
	<-done
	s.logger.Info("Server stopped successfull")
	return nil
}
