package main

import (
	"io"
	"os"
	"primsvc/internal/models/dto/requests"
	"time"

	"encoding/json"
	"log/slog"
	"net/http"

	"primsvc/internal/config"
	"primsvc/internal/lib/logger/sl"
	"primsvc/internal/models/dto/responses"
	"primsvc/internal/storage/sqlite"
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

	// AddURL / GetURLs
	http.HandleFunc("/links", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost { // POST для добавления URL
			var p = make([]byte, r.ContentLength)
			n, err := r.Body.Read(p)
			if err != nil && err != io.EOF {
				log.Error("Ошибка чтения запроса", err.Error())
				return
			}
			if n != len(p) {
				log.Error("Не все данные запроса прочитаны!")
				return
			}
			var req = requests.AddURLRequestDTO{}
			err = json.Unmarshal(p, &req)
			if err != nil {
				log.Error("Ошибка десериализации запроса!", err.Error())
				return
			}
			shortURLCode, err := storage.AddURL(req.Url)
			if err != nil {
				log.Error("Ошибка добавление URL в БД", err.Error())
				return
			}
			resp, err := json.Marshal(responses.AddURLResponseDTO{ShortCode: shortURLCode})
			if err != nil {
				log.Error("Ошибка сериализации ответа", err.Error())
				return
			}
			w.Header().Set("Accept", "application/json")
			w.Header().Set("Content-Type", "application/json")
			_, err = w.Write(resp)
			if err != nil {
				log.Error("Ошибка отправки ответа", err.Error())
				return
			}
		} else if r.Method == http.MethodGet { // GET для получения списка URL
			limit := r.URL.Query().Get("limit")
			offset := r.URL.Query().Get("offset")
			log.Debug(limit, offset)
		} else {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}
	})

	// GetURL
	http.HandleFunc("/links/{short_code}", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}
		shortCode := r.PathValue("short_code")
		if shortCode == "" {
			http.NotFound(w, r)
			return
		}
		url, visits, err := storage.GetURL(shortCode)
		if err != nil {
			return
		}
		resp, err := json.Marshal(responses.GetURLResponseDTO{URL: url, Visits: visits})
		if err != nil {
			log.Error("Ошибка сериализации ответа", err.Error())
			return
		}
		w.Header().Set("Accept", "application/json")
		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write(resp)
		if err != nil {
			log.Error("Ошибка отправки ответа", err.Error())
			return
		}
	})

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
