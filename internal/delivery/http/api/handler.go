// Package api — HTTP-слой: разбор запросов, вызов service, формирование ответов.
package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/datolato/vinyl-lookup/internal/provider/discogs"
	"github.com/datolato/vinyl-lookup/internal/service"
)

// API — обработчики HTTP.
type API struct {
	module *service.Module
}

// New собирает HTTP-слой поверх Module сервисов.
func New(m *service.Module) *API { return &API{module: m} }

type errorBody struct {
	Error   string `json:"error"`
	Barcode string `json:"barcode,omitempty"`
}

// HandleLookup — GET /api/v1/lookup?barcode=...[&tracks=1]
func (a *API) HandleLookup(w http.ResponseWriter, r *http.Request) {
	res, err := a.module.Lookup.Lookup(r.Context(),
		r.URL.Query().Get("barcode"),
		r.URL.Query().Get("tracks") == "1",
	)

	switch {
	case errors.Is(err, service.ErrBadBarcode):
		writeJSON(w, http.StatusBadRequest, errorBody{
			Error: "параметр barcode обязателен: цифры EAN/UPC (дефисы и пробелы допустимы)",
		})
	case errors.Is(err, discogs.ErrRateLimited):
		writeJSON(w, http.StatusTooManyRequests, errorBody{Error: "Discogs: превышен лимит запросов, повторите позже"})
	case errors.Is(err, discogs.ErrUnavailable):
		writeJSON(w, http.StatusBadGateway, errorBody{Error: "Discogs: сервис недоступен"})
	case err != nil:
		writeJSON(w, http.StatusBadGateway, errorBody{Error: err.Error()})
	case res.Release == nil:
		writeJSON(w, http.StatusNotFound, errorBody{Error: "релиз по штрих-коду не найден", Barcode: res.Barcode})
	default:
		writeJSON(w, http.StatusOK, res)
	}
}

// HandleHealth — GET /healthz
func (a *API) HandleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
