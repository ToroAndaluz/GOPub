package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"log/slog"
	"net/http"

	"primsvc/internal/config"
	"primsvc/internal/handlers"
	"primsvc/internal/middleware"
	"primsvc/internal/repositories/cache"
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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbRepository, err := sqlite.NewURLRepository(config.StoragePath)
	if err != nil {
		log.Error("БД недоступна!", err.Error())
		os.Exit(1)
	}
	cacheRepository := cache.NewCacheRepository()
	service := services.NewURLService(dbRepository, cacheRepository)
	handler := handlers.NewMainHandler(service, log)

	// Добавление хендлеров
	http.HandleFunc("/login", handler.LoginHandler)
	http.Handle("/links", middleware.JWTMiddleware(http.HandlerFunc(handler.AddURLGetURLS)))
	http.Handle("/links/{short_code}", middleware.JWTMiddleware(http.HandlerFunc(handler.GetURLDeleteURL)))
	http.Handle("/links/{short_code}/stats", middleware.JWTMiddleware(http.HandlerFunc(handler.GetStats)))

	// Создание и запуск сервера
	server := http.Server{
		Addr:         config.ServerAddr,
		Handler:      http.DefaultServeMux,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		if wsErr := server.ListenAndServe(); wsErr != nil && !errors.Is(wsErr, http.ErrServerClosed) {
			log.Error("Не удается запустить веб-сервер: " + wsErr.Error())
		}
	}()

	<-ctx.Done()
	stop()

	cancelCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = server.Shutdown(cancelCtx); err != nil {
		log.Error("Ошибка при завершении работы сервера: " + err.Error())
	} else {
		log.Info("Сервер корректно завершил работу.")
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
