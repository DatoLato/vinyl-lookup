package discogs

import "errors"

// ErrNotFound — по запросу ничего не нашлось.
var ErrNotFound = errors.New("discogs: not found")

// ErrRateLimited — лимит запросов исчерпан после всех повторов.
var ErrRateLimited = errors.New("discogs: rate limited")

// ErrUnavailable — сервис отвечает 5xx после всех повторов.
var ErrUnavailable = errors.New("discogs: service unavailable")
