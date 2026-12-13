package api

import "net/http"

// Register навешивает маршруты на роутер.
func Register(mux *http.ServeMux, a *API) {
	mux.HandleFunc("GET /api/v1/lookup", a.HandleLookup)
	mux.HandleFunc("GET /healthz", a.HandleHealth)
}
