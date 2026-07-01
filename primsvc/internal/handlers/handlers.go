package handlers

import (
	"io"

	"encoding/json"
	"log/slog"
	"net/http"

	"primsvc/internal/models/dto/requests"
	"primsvc/internal/models/dto/responses"
	"primsvc/internal/services"
)

type MainHandler struct {
	urlService services.URLService
	log        *slog.Logger
}

func NewMainHandler(urlService services.URLService, log *slog.Logger) *MainHandler {
	return &MainHandler{urlService, log}
}

func (h *MainHandler) AddURLGetURLS(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost { // POST для добавления URL
		var p = make([]byte, r.ContentLength)
		n, err := r.Body.Read(p)
		if err != nil && err != io.EOF {
			h.log.Error("Ошибка чтения запроса", err.Error())
			return
		}
		if n != len(p) {
			h.log.Error("Не все данные запроса прочитаны!")
			return
		}
		var req = requests.AddURLRequestDTO{}
		err = json.Unmarshal(p, &req)
		if err != nil {
			h.log.Error("Ошибка десериализации запроса!", err.Error())
			return
		}
		shortURLCode, err := h.urlService.AddNewURL(req.Url)
		if err != nil {
			h.log.Error("Ошибка добавление URL в БД", err.Error())
			return
		}
		resp, err := json.Marshal(responses.AddURLResponseDTO{ShortCode: shortURLCode})
		if err != nil {
			h.log.Error("Ошибка сериализации ответа", err.Error())
			return
		}
		w.Header().Set("Accept", "application/json")
		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write(resp)
		if err != nil {
			h.log.Error("Ошибка отправки ответа", err.Error())
			return
		}
	} else if r.Method == http.MethodGet { // GET для получения списка URL
		limit := r.URL.Query().Get("limit")
		offset := r.URL.Query().Get("offset")
		h.log.Debug(limit, offset)
	} else {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
}

func (h *MainHandler) GetURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		http.NotFound(w, r)
		return
	}
	url, visits, err := h.urlService.GetExistingURL(shortCode)
	if err != nil {
		return
	}
	resp, err := json.Marshal(responses.GetURLResponseDTO{URL: url, Visits: visits})
	if err != nil {
		h.log.Error("Ошибка сериализации ответа", err.Error())
		return
	}
	w.Header().Set("Accept", "application/json")
	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(resp)
	if err != nil {
		h.log.Error("Ошибка отправки ответа", err.Error())
		return
	}
}
