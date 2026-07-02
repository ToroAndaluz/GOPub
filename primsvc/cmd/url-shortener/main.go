package main

import (
	"os"
	"primsvc/internal/repositories/cache"
	"time"

	"log/slog"
	"net/http"

	"primsvc/internal/config"
	"primsvc/internal/handlers"
	"primsvc/internal/repositories/sqlite"
	"primsvc/internal/services"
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

	dbRepository, err := sqlite.NewURLRepository(config.StoragePath)
	if err != nil {
		log.Error("БД недоступна!", err.Error())
		os.Exit(1)
	}
	cacheRepository := cache.NewCacheRepository()
	service := services.NewURLService(dbRepository, cacheRepository)
	handler := handlers.NewMainHandler(service, log)

	// Добавление хендлеров
	http.HandleFunc("/links", handler.AddURLGetURLS)
	http.HandleFunc("/links/{short_code}", handler.GetURLDeleteURL)
	http.HandleFunc("/links/{short_code}/stats", handler.GetStats)

	// Создание и запуск сервера
	server := http.Server{
		Addr:         config.ServerAddr,
		Handler:      http.DefaultServeMux,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
	wsErr := server.ListenAndServe()
	if wsErr != nil {
		log.Error("Не удается запустить веб-сервер: " + wsErr.Error())
	}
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
