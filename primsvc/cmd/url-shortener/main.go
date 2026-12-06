package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"primsvc/internal/config"
	"primsvc/internal/handlers"
	"primsvc/internal/middleware"
	"primsvc/internal/repositories/cache/redis"
	"primsvc/internal/repositories/db/sqlite"
	"primsvc/internal/services"
	"primsvc/log"
)

func init() {
	config.MustLoadConfig()
}

func main() {
	log.Log.Info("Starting up")
	log.Log.Debug("DEBUG enabled.")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbRepository, err := sqlite.NewRepository(config.StoragePath)
	if err != nil {
		log.Log.Error("БД недоступна!", err.Error())
		os.Exit(1)
	}
	defer dbRepository.Close()
	cacheRepository := redis.NewRepository()
	defer cacheRepository.Close()
	service := services.NewURLService(cacheRepository, dbRepository)
	handler := handlers.NewMainHandler(service)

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
			log.Log.Error("Не удается запустить веб-сервер: " + wsErr.Error())
		}
	}()

	<-ctx.Done()
	stop()

	cancelCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = server.Shutdown(cancelCtx); err != nil {
		log.Log.Error("Ошибка при завершении работы сервера: " + err.Error())
	} else {
		log.Log.Info("Сервер корректно завершил работу.")
	}
}
