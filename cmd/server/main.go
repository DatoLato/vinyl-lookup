// REST-сервис поиска пластинок по штрих-коду в Discogs.
//
// Переменные окружения:
//
//	PORT          — порт (по умолчанию 8080)
//	DISCOGS_TOKEN — персональный токен Discogs (Settings -> Developers)
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	api "github.com/datolato/vinyl-lookup/internal/delivery/http/api"
	"github.com/datolato/vinyl-lookup/internal/provider/discogs"
	"github.com/datolato/vinyl-lookup/internal/service"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := envOr("PORT", "8080")
	token := os.Getenv("DISCOGS_TOKEN")
	if token == "" {
		log.Printf("ВНИМАНИЕ: DISCOGS_TOKEN не задан — запросы будут отвечать 502")
	}

	// провайдеры → сервисы → delivery
	dg := discogs.NewClient(token)
	module := service.NewModule(dg)
	apiLayer := api.New(module)

	mux := http.NewServeMux()
	api.Register(mux, apiLayer)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 60 * time.Second,
	}
	log.Printf("listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
