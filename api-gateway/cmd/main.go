package main

import (
	"api-gateway/internal/app"
	"api-gateway/internal/config"
	"api-gateway/internal/delivery/middleware"
	"api-gateway/internal/delivery/server"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	deps, err := app.Initialize(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer deps.Close()

	srv := server.NewServer(deps.Config, deps.Logger)
	srv.Use(middleware.AuthMiddleware(deps.JWTService, deps.Config))
	srv.RegisterGraphQL(deps.GraphQLResolver, deps.TracerProvider.Tracer(cfg.ServiceName))

	if err := srv.Start(); err != nil {
		log.Printf("Server error: %v", err)
	}
}
