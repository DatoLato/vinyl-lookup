package service

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/datolato/vinyl-lookup/internal/provider/discogs"
)

// ErrBadBarcode — штрих-код не похож на EAN/UPC.
var ErrBadBarcode = errors.New("service: некорректный штрих-код")

// LookupService — поиск пластинки по штрих-коду.
type LookupService struct {
	dg *discogs.Client
}

// NewLookupService создаёт сервис поверх провайдера Discogs.
func NewLookupService(dg *discogs.Client) *LookupService {
	return &LookupService{dg: dg}
}

// Release — DTO релиза для delivery-слоя.
type Release struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Artist        string  `json:"artist"`
	Year          string  `json:"year,omitempty"`
	Country       string  `json:"country,omitempty"`
	Format        string  `json:"format,omitempty"`
	Color         string  `json:"color,omitempty"`
	Label         string  `json:"label,omitempty"`
	CatalogNumber string  `json:"catalog_number,omitempty"`
	CoverURL      string  `json:"cover_url,omitempty"`
	CoverThumbURL string  `json:"cover_thumb_url,omitempty"`
	Tracks        []Track `json:"tracks,omitempty"`
}

// Track — DTO трека.
type Track struct {
	Position string `json:"position,omitempty"`
	Title    string `json:"title"`
	Duration string `json:"duration,omitempty"`
}

// LookupResult — результат поиска.
type LookupResult struct {
	Barcode string   `json:"barcode"`
	Release *Release `json:"release,omitempty"` // nil — не найдено
}

// Lookup ищет релиз по штрих-коду в Discogs и возвращает данные для ответа.
// Release == nil означает «не найдено» (решение об HTTP-коде — за delivery).
func (s *LookupService) Lookup(ctx context.Context, rawBarcode string, withTracks bool) (LookupResult, error) {
	bc := NormalizeBarcode(rawBarcode)
	if bc == "" {
		return LookupResult{}, ErrBadBarcode
	}

	res, err := s.dg.Search(ctx, discogs.SearchParams{Barcode: bc, PerPage: 3})
	if err != nil {
		return LookupResult{}, err
	}
	if len(res) == 0 {
		return LookupResult{Barcode: bc}, nil
	}
	first := res[0]

	out := &Release{
		ID:            strconv.FormatInt(first.ID, 10),
		Title:         first.Title,
		Artist:        first.Artist,
		Year:          first.Year,
		Country:       first.Country,
		Format:        first.Format,
		Label:         first.Label,
		CatalogNumber: first.CatNo,
		CoverURL:      first.CoverURL,
		CoverThumbURL: first.Thumb,
	}
	var formats []discogs.FormatInfo
	if withTracks {
		full, err := s.dg.GetRelease(ctx, first.ID)
		if err != nil && !errors.Is(err, discogs.ErrNotFound) {
			return LookupResult{}, err
		}
		if full != nil {
			for _, t := range full.Tracks {
				out.Tracks = append(out.Tracks, Track{Position: t.Position, Title: t.Title, Duration: t.Duration})
			}
			formats = full.Formats
			// Поиск иногда отдаёт формат пустым — собираем из полного релиза.
			if out.Format == "" {
				out.Format = formatFromDetail(full.Formats)
			}
		}
	}
	out.Color = collectColors(first.Format, formats)
	return LookupResult{Barcode: bc, Release: out}, nil
}

// NormalizeBarcode оставляет только цифры; EAN/UPC — от 8 до 14 цифр.
func NormalizeBarcode(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	out := b.String()
	if len(out) < 8 || len(out) > 14 {
		return ""
	}
	return out
}
