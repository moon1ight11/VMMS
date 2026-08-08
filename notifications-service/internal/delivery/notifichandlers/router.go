package notifichandlers

import (
	"context"
	"fmt"
	"net/http"
	"notifications-service/internal/config"
	"notifications-service/internal/delivery/middleware"

	"go.opentelemetry.io/otel/trace"
)

type Router struct {
	notifhandlers *Notificationshandlers
	server        *http.Server
	cfg           *config.Config
	tracer        trace.Tracer
}

func NewRouter(notifhandlers *Notificationshandlers, cfg *config.Config, tracer trace.Tracer) *Router {
	return &Router{
		notifhandlers: notifhandlers,
		cfg:           cfg,
		tracer:        tracer,
	}
}

func (r *Router) Init() {
	mux := http.NewServeMux()

	var handler http.Handler = http.HandlerFunc(r.notifhandlers.NotificHandle)
	handler = middleware.TracingMiddleware(r.tracer)(handler)

	mux.Handle("/notifications", handler)

	r.server = &http.Server{
		Addr:    fmt.Sprintf("%s:%s", r.cfg.Server.Host, r.cfg.Server.Port),
		Handler: mux,
	}
}

func (r *Router) Start() error {
	if r.server == nil {
		r.Init()
	}
	return r.server.ListenAndServe()
}

func (r *Router) Shutdown(ctx context.Context) error {
	if r.server != nil {
		return r.server.Shutdown(ctx)
	}
	return nil
}
