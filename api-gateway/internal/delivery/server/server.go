package server

import (
	"api-gateway/internal/config"
	"api-gateway/internal/delivery/graph/generated"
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
	"go.opentelemetry.io/otel/trace"
)

type Server struct {
	cfg    *config.Config
	logger logger.Logger
	router *http.ServeMux
	mw     []func(http.Handler) http.Handler
	server *http.Server
}

func NewServer(cfg *config.Config, logger logger.Logger) *Server {
	return &Server{
		cfg:    cfg,
		router: http.NewServeMux(),
		logger: logger,
	}
}

func (s *Server) Use(mw ...func(http.Handler) http.Handler) {
	s.mw = append(s.mw, mw...)
}

func (s *Server) RegisterGraphQL(resolver generated.ResolverRoot, tracer trace.Tracer) {
	srv := handler.NewDefaultServer(
		generated.NewExecutableSchema(
			generated.Config{Resolvers: resolver},
		),
	)

	var finalHandler http.Handler = srv

	finalHandler = middleware.CorsMiddleware(finalHandler)
	finalHandler = middleware.TracingMiddleware(tracer)(finalHandler)
	finalHandler = middleware.ResponseWriterMiddleware(finalHandler)

	for _, mw := range s.mw {
		finalHandler = mw(finalHandler)
	}

	s.router.Handle("/query", finalHandler)
	s.router.Handle("/playground", playground.Handler("GraphQL playground", "/query"))
}

func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%s", s.cfg.Server.Host, s.cfg.Server.Port)

	s.server = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  s.cfg.Server.ReadTimeout,
		WriteTimeout: s.cfg.Server.WriteTimeout,
		IdleTimeout:  s.cfg.Server.IdleTimeout,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	serverErr := make(chan error, 1)
	go func() {
		s.logger.Info("Server starting", "addr", addr)
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- fmt.Errorf("server.ListenAndServe: %w", err)
		}
	}()

	select {
	case sig := <-quit:
		s.logger.Info("Received shutdown signal", "signal", sig.String())
	case err := <-serverErr:
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		s.logger.Error("Server forced to shutdown", "error", err)
		return fmt.Errorf("server.Shutdown: %w", err)
	}

	s.logger.Info("Server stopped")
	return nil
}
