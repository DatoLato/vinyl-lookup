package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datolato/vinyl-lookup/internal/provider/discogs"
	"github.com/datolato/vinyl-lookup/internal/service"
)

const searchJSON = `{"pagination":{"items":1},"results":[{"id":16144133,"type":"release","title":"Toto - Toto IV","country":"US","year":"2020","label":["Columbia"],"catno":"19075801121","thumb":"https://i.discogs.com/thumb.jpg","cover_image":"https://i.discogs.com/cover.jpg","resource_url":"https://api.discogs.com/releases/16144133"}]}`

const detailJSON = `{"id":16144133,"title":"Toto IV","year":2020,"artists":[{"name":"Toto"}],"labels":[{"name":"Columbia","catno":"19075801121"}],"tracklist":[{"position":"A1","title":"Rosanna","duration":"4:15"}],"formats":[{"name":"Vinyl","qty":"1","text":"Red","descriptions":["LP","Album","Reissue","Red"]}]}`

func newAPI(t *testing.T, searchBody string) (*API, *http.ServeMux) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/releases/") {
			w.Write([]byte(detailJSON))
			return
		}
		w.Write([]byte(searchBody))
	}))
	t.Cleanup(srv.Close)
	dg := discogs.NewClient("tok",
		discogs.WithBaseURL(srv.URL),
		discogs.WithLimiter(discogs.NewLimiter(time.Millisecond)),
	)
	api := New(service.NewModule(dg))
	mux := http.NewServeMux()
	Register(mux, api)
	return api, mux
}

func do(t *testing.T, mux *http.ServeMux, url string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	var body map[string]any
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("невалидный JSON: %v: %s", err, w.Body.String())
		}
	}
	return w.Code, body
}

func TestLookup200(t *testing.T) {
	_, mux := newAPI(t, searchJSON)
	code, body := do(t, mux, "/api/v1/lookup?barcode=19-0758-01121&tracks=1")
	if code != http.StatusOK {
		t.Fatalf("status: %d, body: %v", code, body)
	}
	if body["barcode"] != "19075801121" {
		t.Errorf("barcode: %v", body["barcode"])
	}
	rel, _ := body["release"].(map[string]any)
	if rel["title"] != "Toto IV" || rel["artist"] != "Toto" {
		t.Errorf("release: %v", rel)
	}
	if rel["cover_url"] != "https://i.discogs.com/cover.jpg" {
		t.Errorf("cover_url: %v", rel["cover_url"])
	}
	if rel["color"] != "Red" {
		t.Errorf("color: %v", rel["color"])
	}
	tracks, _ := rel["tracks"].([]any)
	if len(tracks) != 1 {
		t.Errorf("tracks: %v", rel["tracks"])
	}
}

func TestLookup404(t *testing.T) {
	_, mux := newAPI(t, `{"pagination":{"items":0},"results":[]}`)
	code, body := do(t, mux, "/api/v1/lookup?barcode=074643772810")
	if code != http.StatusNotFound {
		t.Fatalf("status: %d, body: %v", code, body)
	}
	if body["barcode"] != "074643772810" {
		t.Errorf("barcode: %v", body["barcode"])
	}
}

func TestLookup400(t *testing.T) {
	_, mux := newAPI(t, searchJSON)
	code, _ := do(t, mux, "/api/v1/lookup?barcode=abc")
	if code != http.StatusBadRequest {
		t.Fatalf("status: %d", code)
	}
}

func TestLookup429(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(srv.Close)
	dg := discogs.NewClient("tok",
		discogs.WithBaseURL(srv.URL),
		discogs.WithLimiter(discogs.NewLimiter(time.Millisecond)),
	)
	_, mux := func() (*service.Module, *http.ServeMux) {
		api := New(service.NewModule(dg))
		mux := http.NewServeMux()
		Register(mux, api)
		return nil, mux
	}()
	code, body := do(t, mux, "/api/v1/lookup?barcode=074643772810")
	if code != http.StatusTooManyRequests {
		t.Fatalf("status: %d, body: %v", code, body)
	}
}

func TestHealthz(t *testing.T) {
	_, mux := newAPI(t, searchJSON)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("healthz: %d", w.Code)
	}
}
