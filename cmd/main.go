package main

import (
	"go1fl-sprint6-final-tpl/internal/server"
	"log"
	"os"
)

func main() {
	// Создаём логгер
	logger := log.New(os.Stderr, "SERVER: ", log.LstdFlags)

	// Создаём сервер
	srv := server.New(logger)

	// Запускаем сервер
	logger.Println("starting server on port 8080...")
	if err := srv.HTTPServer.ListenAndServe(); err != nil {
		logger.Fatalf("failed to start server: %v", err)
	}
}
