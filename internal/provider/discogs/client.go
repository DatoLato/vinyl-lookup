package discogs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultBase = "https://api.discogs.com"

// Client — клиент database API Discogs с персональным токеном.
type Client struct {
	hc         httpDoer
	base       string
	token      string
	limiter    *Limiter
	maxRetries int
}

// Option — опция конфигурации Client.
type Option func(*Client)

// WithHTTP подменяет HTTP-клиент (для тестов).
func WithHTTP(c *http.Client) Option { return func(d *Client) { d.hc = c } }

// WithBaseURL подменяет базовый URL API (для тестов).
func WithBaseURL(u string) Option { return func(d *Client) { d.base = u } }

// WithLimiter подменяет рит-лимитер (в тестах — ускоренный).
func WithLimiter(l *Limiter) Option { return func(d *Client) { d.limiter = l } }

// NewClient создаёт клиент. Токен берётся из настроек аккаунта Discogs
// (Settings -> Developers -> Personal access token).
func NewClient(token string, opts ...Option) *Client {
	d := &Client{
		hc:         &http.Client{Timeout: 15 * time.Second},
		base:       DefaultBase,
		token:      token,
		limiter:    NewLimiter(1050 * time.Millisecond),
		maxRetries: 3,
	}
	for _, o := range opts {
		o(d)
	}
	return d
}

// SearchParams — параметры поиска в базе Discogs.
type SearchParams struct {
	Artist       string
	ReleaseTitle string
	Barcode      string
	Catno        string
	Type         string // по умолчанию "release"
	PerPage      int    // по умолчанию 10
}

// Search выполняет поиск релизов.
func (d *Client) Search(ctx context.Context, q SearchParams) ([]Release, error) {
	if q.Artist == "" && q.ReleaseTitle == "" && q.Barcode == "" && q.Catno == "" {
		return nil, fmt.Errorf("discogs: пустой запрос: заполните хотя бы одно поле")
	}
	typ := q.Type
	if typ == "" {
		typ = "release"
	}
	perPage := q.PerPage
	if perPage <= 0 {
		perPage = 10
	}
	v := url.Values{"type": []string{typ}, "per_page": []string{fmt.Sprint(perPage)}}
	if q.Artist != "" {
		v.Set("artist", q.Artist)
	}
	if q.ReleaseTitle != "" {
		v.Set("release_title", q.ReleaseTitle)
	}
	if q.Barcode != "" {
		v.Set("barcode", q.Barcode)
	}
	if q.Catno != "" {
		v.Set("catno", q.Catno)
	}
	u := d.base + "/database/search?" + v.Encode()

	var resp searchResponse
	if err := d.do(ctx, u, &resp); err != nil {
		return nil, err
	}
	out := make([]Release, 0, len(resp.Results))
	for _, r := range resp.Results {
		out = append(out, r.toRelease())
	}
	return out, nil
}

// GetRelease возвращает полный релиз по ID с трек-листом и картинками.
func (d *Client) GetRelease(ctx context.Context, id int64) (*ReleaseDetail, error) {
	u := fmt.Sprintf("%s/releases/%d", d.base, id)
	var r releaseDetailJSON
	if err := d.do(ctx, u, &r); err != nil {
		return nil, err
	}
	return r.toDetail(), nil
}

func (d *Client) do(ctx context.Context, u string, out any) error {
	if err := d.limiter.Wait(ctx); err != nil {
		return err
	}
	resp, err := getWithRetry(ctx, d.hc, func() (*http.Request, error) {
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Discogs token="+d.token)
		req.Header.Set("User-Agent", "VinylCatalog/0.1")
		req.Header.Set("Accept", "application/vnd.discogs.v2.discogs+json")
		return req, nil
	}, d.maxRetries)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case resp.StatusCode == http.StatusUnauthorized:
		return fmt.Errorf("discogs: 401 Unauthorized — проверьте токен")
	case resp.StatusCode >= 400:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("discogs: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Release — результат поиска в Discogs.
type Release struct {
	ID          int64
	Artist      string
	Title       string
	Year        string
	Country     string
	Label       string
	CatNo       string
	Format      string
	Thumb       string
	CoverURL    string
	ResourceURL string
	Barcodes    []string
}

// ReleaseDetail — полный релиз Discogs.
type ReleaseDetail struct {
	ID          int64
	Title       string
	Year        int
	Country     string
	Artists     []string
	Labels      []LabelInfo
	Tracks      []Track
	Formats     []FormatInfo
	CoverURL    string
	ResourceURL string
}

type searchResponse struct {
	Results []resultJSON `json:"results"`
}

type resultJSON struct {
	ID          int64    `json:"id"`
	Type        string   `json:"type"`
	Title       string   `json:"title"` // формат "Artist - Release"
	Country     string   `json:"country"`
	Year        string   `json:"year"`
	Label       []string `json:"label"`
	Catno       string   `json:"catno"`
	Format      []string `json:"format"`
	Barcode     []string `json:"barcode"`
	Thumb       string   `json:"thumb"`
	CoverImage  string   `json:"cover_image"`
	ResourceURL string   `json:"resource_url"`
}

func (r resultJSON) toRelease() Release {
	artist, title := r.Title, ""
	if i := strings.Index(r.Title, " - "); i >= 0 {
		artist, title = r.Title[:i], r.Title[i+3:]
	}
	format := strings.Join(r.Format, ", ")
	label := ""
	if len(r.Label) > 0 {
		label = r.Label[0]
	}
	return Release{
		ID: r.ID, Artist: artist, Title: title, Year: r.Year, Country: r.Country,
		Label: label, CatNo: r.Catno, Format: format,
		Thumb: r.Thumb, CoverURL: r.CoverImage, ResourceURL: r.ResourceURL, Barcodes: r.Barcode,
	}
}

type releaseDetailJSON struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Year    int    `json:"year"`
	Country string `json:"country"`
	Labels  []struct {
		Name  string `json:"name"`
		Catno string `json:"catno"`
	} `json:"labels"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Formats []struct {
		Name         string   `json:"name"`
		Qty          string   `json:"qty"`
		Text         string   `json:"text"`
		Descriptions []string `json:"descriptions"`
	} `json:"formats"`
	Tracklist []struct {
		Position string `json:"position"`
		Title    string `json:"title"`
		Duration string `json:"duration"`
	} `json:"tracklist"`
	Images []struct {
		URI  string `json:"uri"`
		Type string `json:"type"`
	} `json:"images"`
	ResourceURL string `json:"resource_url"`
}

func (r releaseDetailJSON) toDetail() *ReleaseDetail {
	d := &ReleaseDetail{
		ID: r.ID, Title: r.Title, Year: r.Year, Country: r.Country,
		ResourceURL: r.ResourceURL,
	}
	for _, a := range r.Artists {
		d.Artists = append(d.Artists, a.Name)
	}
	for _, l := range r.Labels {
		d.Labels = append(d.Labels, LabelInfo{Label: l.Name, CatalogNumber: l.Catno})
	}
	for _, f := range r.Formats {
		d.Formats = append(d.Formats, FormatInfo{Name: f.Name, Qty: f.Qty, Text: f.Text, Descriptions: f.Descriptions})
	}
	for _, t := range r.Tracklist {
		d.Tracks = append(d.Tracks, Track{Position: t.Position, Title: t.Title, Duration: t.Duration})
	}
	for _, im := range r.Images {
		if im.Type == "primary" && d.CoverURL == "" {
			d.CoverURL = im.URI
		}
	}
	return d
}
