package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Evgeny-Vorobiev/go1fl-sprint6-final-tpl/internal/handlers"
)

// Server структура сервера с логгером и HTTP-сервером
type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

// New создаёт новый сервер с роутером и зарегистрированными хендлерами
func New(logger *log.Logger) *Server {
	r := http.NewServeMux()

	// Регистрируем хендлеры
	r.HandleFunc("/", handlers.ServeHTML)
	r.HandleFunc("/upload", handlers.UploadHandler)

	// Создаём экземпляр HTTP-сервера
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		Logger:     logger,
		HTTPServer: httpServer,
	}
}
