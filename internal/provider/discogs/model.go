// Package discogs — клиент database API Discogs для каталогизации винила.
// Только стандартная библиотека.
package discogs

// LabelInfo — лейбл издания и каталожный номер.
type LabelInfo struct {
	Label         string
	CatalogNumber string
}

// Track — трек релиза.
type Track struct {
	Position string
	Title    string
	// Длительность (как отдаёт Discogs: "4:15"); пусто, если неизвестна.
	Duration string
}
