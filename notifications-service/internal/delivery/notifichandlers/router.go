package notifichandlers

import (
	"context"
	"fmt"
	"net/http"
	"notifications-service/internal/config"
)

type Router struct {
	notifhandlers *Notificationshandlers
	server        *http.Server
	cfg           *config.Config
}

func NewRouter(notifhandlers *Notificationshandlers, cfg *config.Config) *Router {
	return &Router{
		notifhandlers: notifhandlers,
		cfg:           cfg,
	}
}

func (r *Router) Init() {
	mux := http.NewServeMux()
	mux.HandleFunc("/notifications", r.notifhandlers.NotificHandle)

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
