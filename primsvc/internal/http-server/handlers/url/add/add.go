package add

import (
	"log/slog"
	"net/http"
	"primsvc/internal/lib/api/response"

	"github.com/go-chi/render"
)

type Request struct {
	URL string `json:"url"`
}

type Response struct {
	Alias string `json:"alias"`
	response.Response
}

type URLAdder interface {
	AddURL(newURL string) (string, error)
}

func New(log *slog.Logger, urlAdder URLAdder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const fName = "handlers.url.add.New"

		var req Request
		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			return
		}
		log.Info("Запрос: ", req)
		alias, err := urlAdder.AddURL(req.URL)
		if err != nil {
			log.Error(err.Error())
			return
		}
		render.JSON(w, r, Response{
			Alias: alias,
			Response: response.Response{
				Status: "OK",
				Error:  "",
			},
		})
	}
}
