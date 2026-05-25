package main

import (
	"api-gateway/internal/app"
	"api-gateway/internal/delivery/server"
	"log"
)

func main() {
	// инициализируем зависимости зависимостей
	deps, err := app.Initialize()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer deps.Close() 

	// создаем сервер
	srv := server.NewServer(deps.Config, deps.Logger, deps.TracerProvider)
	srv.RegisterGraphQL(deps.GraphQLResolver, deps.JWTService)

	// запускаем сервер
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
