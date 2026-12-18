package discogs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const searchJSON = `{
  "pagination": {"items": 1, "page": 1, "pages": 1},
  "results": [{
    "id": 1144986,
    "type": "release",
    "title": "Toto - Toto IV",
    "country": "US",
    "year": "1982",
    "label": ["Columbia"],
    "catno": "FC 37728",
    "format": ["Vinyl", "LP", "Album"],
    "barcode": ["074643772810"],
    "thumb": "https://i.discogs.com/thumb.jpg",
    "cover_image": "https://i.discogs.com/cover.jpg",
    "resource_url": "https://api.discogs.com/releases/1144986"
  }]
}`

const detailJSON = `{
  "id": 1144986,
  "title": "Toto IV",
  "year": 1982,
  "country": "US",
  "labels": [{"name": "Columbia", "catno": "FC 37728"}],
  "artists": [{"name": "Toto"}],
  "tracklist": [
    {"position": "A1", "title": "Rosanna", "duration": "4:15"},
    {"position": "A2", "title": "Make Believe", "duration": "3:58"}
  ],
  "images": [{"uri": "https://i.discogs.com/full.jpg", "type": "primary"}],
  "formats": [{"name": "Vinyl", "qty": "1", "text": "Red", "descriptions": ["LP", "Album", "Red"]}],
  "resource_url": "https://api.discogs.com/releases/1144986"
}`

func newTestClient(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient("test-token",
		WithBaseURL(srv.URL),
		WithLimiter(NewLimiter(time.Millisecond)),
	), srv
}

func TestSearchSendsTokenAndParses(t *testing.T) {
	var gotAuth, gotQuery string
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotQuery = r.URL.RawQuery
		w.Write([]byte(searchJSON))
	})

	res, err := c.Search(context.Background(), SearchParams{Artist: "Toto", ReleaseTitle: "Toto IV", PerPage: 5})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if gotAuth != "Discogs token=test-token" {
		t.Errorf("Authorization: %q", gotAuth)
	}
	for _, want := range []string{"artist=Toto", "release_title=Toto+IV", "type=release"} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("query %q не содержит %q", gotQuery, want)
		}
	}
	if len(res) != 1 {
		t.Fatalf("want 1 result, got %d", len(res))
	}
	r := res[0]
	if r.Artist != "Toto" || r.Title != "Toto IV" || r.CatNo != "FC 37728" || r.Year != "1982" {
		t.Errorf("parsed: %+v", r)
	}
	if r.CoverURL == "" {
		t.Error("cover_image потерян")
	}
}

func TestGetRelease(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/releases/1144986") {
			t.Errorf("unexpected path: %q", r.URL.Path)
		}
		w.Write([]byte(detailJSON))
	})
	d, err := c.GetRelease(context.Background(), 1144986)
	if err != nil {
		t.Fatalf("GetRelease: %v", err)
	}
	if d.Title != "Toto IV" || len(d.Tracks) != 2 || d.Tracks[0].Position != "A1" {
		t.Errorf("detail: %+v", d)
	}
	if d.CoverURL != "https://i.discogs.com/full.jpg" {
		t.Errorf("cover: %q", d.CoverURL)
	}
	if len(d.Formats) != 1 || d.Formats[0].Text != "Red" || d.Formats[0].Qty != "1" {
		t.Errorf("formats: %+v", d.Formats)
	}
}

func TestEmptyQuery(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("запрос не должен был выполниться")
	})
	if _, err := c.Search(context.Background(), SearchParams{}); err == nil {
		t.Fatal("ожидали ошибку пустого запроса")
	}
}
