package handlers

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"primsvc/internal/middleware"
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

func (h *MainHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var p = make([]byte, 200)
	read, err := r.Body.Read(p)
	if err != nil && err != io.EOF {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	userID := string(p[:read])
	if userID == "" {
		http.Error(w, "Не указано имя пользователя!", http.StatusBadRequest)
		return
	}

	// todo: проверить юзера.

	claims := middleware.MyClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(middleware.JwtSecret)
	if err != nil {
		http.Error(w, "Ошибка генерации токена", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Accept", "application/json")
	w.Header().Set("Content-Type", "application/json")

	_, err = w.Write([]byte(tokenString))
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
	}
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
		_, err = w.Write(resp)
		if err != nil {
			h.log.Error("Ошибка отправки ответа", err.Error())
			return
		}
	} else if r.Method == http.MethodGet { // GET для получения списка URL
		limit := r.URL.Query().Get("limit")
		offset := r.URL.Query().Get("offset")
		if limit == "" || offset == "" {
			http.Error(w, "Не указаны параметры", http.StatusBadRequest)
			return
		}
		iLimit, err := strconv.Atoi(limit)
		if err != nil {
			h.log.Error("Ошибка преобразования параметра limit", err.Error())
			return
		}
		iOffset, err := strconv.Atoi(offset)
		if err != nil {
			h.log.Error("Ошибка преобразования параметра offset", err.Error())
			return
		}
		urls, visits, err := h.urlService.GetURLs(iLimit, iOffset)
		if err != nil {
			h.log.Error("Ошибка получения списка ссылок", err.Error())
			return
		}
		var urlsDTo responses.GetURLsResponseDTO
		for i := range urls {
			urlsDTo.URLS = append(urlsDTo.URLS, responses.GetURLResponseDTO{
				URL:    urls[i],
				Visits: visits[i],
			})
		}
		data, err := json.Marshal(urlsDTo)
		if err != nil {
			h.log.Error("Ошибка сериализации запроса!", err.Error())
			return
		}
		_, err = w.Write(data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
}

func (h *MainHandler) GetURLDeleteURL(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodGet { // GET для получения URL
		url, visits, err := h.urlService.GetExistingURL(shortCode)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		resp, err := json.Marshal(responses.GetURLResponseDTO{URL: url, Visits: visits})
		if err != nil {
			h.log.Error("Ошибка сериализации ответа", err.Error())
			return
		}
		_, err = w.Write(resp)
		if err != nil {
			h.log.Error("Ошибка отправки ответа", err.Error())
			return
		}
	} else if r.Method == http.MethodDelete { // DELETE для удаления URL
		err := h.urlService.DeleteExistingURL(shortCode)
		if err != nil {
			h.log.Error("Ошибка удаление URL", err.Error())
			return
		}
	} else {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
}

func (h *MainHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	if shortCode == "" {
		http.NotFound(w, r)
	}
	if r.Method == http.MethodGet {
		stats, err := h.urlService.GetStats(shortCode)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, err = w.Write([]byte(stats))
		if err != nil {
			h.log.Error("Ошибка отправки ответа", err.Error())
		}
	} else {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}
