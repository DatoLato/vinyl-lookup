# vinyl-lookup

Go-сервис поиска пластинок по штрих-коду в Discogs для каталогизации
винильной коллекции. Слоистая архитектура: delivery (HTTP) → service
(бизнес-логика) → provider (Discogs). Только стандартная библиотека.

## Структура

    cmd/server/main.go                       — сборка и запуск (тонкий main)
    internal/delivery/http/api/handler.go    — обработчики HTTP
    internal/delivery/http/api/route.go      — маршруты
    internal/service/module.go               — корень сервисов
    internal/service/lookup_service.go       — бизнес-логика поиска
    internal/provider/discogs/client.go      — транспорт к Discogs API
    internal/provider/discogs/ratelimit.go   — рит-лимит 60 req/min
    internal/provider/discogs/http.go        — ретраи на 429/5xx

## Запуск в Docker

    cp .env.example .env   # вписать DISCOGS_TOKEN
    docker compose up -d --build
    curl "http://localhost:8080/api/v1/lookup?barcode=19075801121&tracks=1"

## Запуск локально

    go test ./...
    PORT=8080 DISCOGS_TOKEN=xxx go run ./cmd/server

## API

    GET /api/v1/lookup?barcode=074643772810[&tracks=1]
    GET /healthz

Ответ (200):

    {
      "barcode": "074643772810",
      "release": {
        "id": "16144133",
        "title": "Toto IV",
        "artist": "Toto",
        "year": "2020",
        "country": "US",
        "format": "Vinyl, LP, Album, Reissue",
        "color": "Red",
        "label": "Columbia",
        "catalog_number": "19075801121",
        "cover_url": "https://i.discogs.com/cover.jpg",
        "cover_thumb_url": "https://i.discogs.com/thumb.jpg",
        "tracks": [{"position": "A1", "title": "Rosanna", "duration": "4:15"}]
      }
    }

Коды: 200 найдено, 400 кривой barcode, 404 не найдено,
429 лимит Discogs, 502 Discogs недоступен.
Штрих-код нормализуется: дефисы и пробелы вырезаются, 8–14 цифр.

