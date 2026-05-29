package main

import (
	"log/slog"
	"net/http"
	"os"
	"primsvc/internal/config"
	"primsvc/internal/http-server/handlers/url/add"
	"primsvc/internal/lib/logger/sl"
	"primsvc/internal/storage/sqlite"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

var log *slog.Logger

func init() {
	config.MustLoadConfig()
	log = setupLogger(config.Env)
}

func main() {
	log.Info("Starting up", slog.String("env", config.Env))
	log.Debug("DEBUG enabled.")

	storage, err := sqlite.New(config.StoragePath)
	if err != nil {
		log.Error("БД недоступна!", sl.Err(err))
		os.Exit(1)
	}

	wsHandler := chi.NewRouter()
	wsHandler.Use(middleware.RequestID)
	wsHandler.Use(middleware.Logger)
	wsHandler.Use(middleware.Recoverer)
	wsHandler.Use(middleware.URLFormat)

	wsHandler.Post("/links", add.New(log, storage))

	// a proposito
	//http.HandleFunc("/links1", func(w http.ResponseWriter, req *http.Request) {
	//	_, err := w.Write([]byte("hello1"))
	//	if err != nil {
	//		log.Error(err.Error())
	//	}
	//})
	//http.HandleFunc("/links2", func(w http.ResponseWriter, req *http.Request) {
	//	_, err := w.Write([]byte("hello2"))
	//	if err != nil {
	//		log.Error(err.Error())
	//	}
	//})
	// ***********

	webServer := http.Server{
		Addr:         config.ServerAddr,
		Handler:      wsHandler,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	if err := webServer.ListenAndServe(); err != nil {
		log.Error("Не удается запустить веб-сервер: ", sl.Err(err))
	}

	log.Info("Останов сервера.")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case envLocal:
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return log
}
