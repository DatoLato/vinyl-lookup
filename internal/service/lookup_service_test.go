package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/datolato/vinyl-lookup/internal/provider/discogs"
)

const searchJSON = `{"pagination":{"items":1},"results":[{"id":16144133,"type":"release","title":"Toto - Toto IV","country":"US","year":"2020","label":["Columbia"],"catno":"19075801121","format":["Vinyl","LP","Album","Reissue"],"thumb":"https://i.discogs.com/thumb.jpg","cover_image":"https://i.discogs.com/cover.jpg","resource_url":"https://api.discogs.com/releases/16144133"}]}`

const detailJSON = `{"id":16144133,"title":"Toto IV","year":2020,"country":"US","labels":[{"name":"Columbia","catno":"19075801121"}],"artists":[{"name":"Toto"}],"tracklist":[{"position":"A1","title":"Rosanna","duration":"4:15"},{"position":"A2","title":"Make Believe","duration":"3:58"}],"images":[{"uri":"https://i.discogs.com/full.jpg","type":"primary"}],"formats":[{"name":"Vinyl","qty":"1","text":"Red","descriptions":["LP","Album","Reissue","Red"]}]}`

func newService(t *testing.T, searchBody string) (*LookupService, *[]string) {
	t.Helper()
	var hits []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits = append(hits, r.URL.Path)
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
	return NewLookupService(dg), &hits
}

func TestLookupHappyPath(t *testing.T) {
	s, _ := newService(t, searchJSON)
	res, err := s.Lookup(context.Background(), "19-0758-01121", true)
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if res.Barcode != "19075801121" {
		t.Errorf("barcode: %q", res.Barcode)
	}
	if res.Release == nil || res.Release.Title != "Toto IV" || res.Release.Artist != "Toto" {
		t.Fatalf("release: %+v", res.Release)
	}
	if res.Release.CatalogNumber != "19075801121" || res.Release.CoverURL == "" {
		t.Errorf("fields: %+v", res.Release)
	}
	if len(res.Release.Tracks) != 2 || res.Release.Tracks[0].Position != "A1" {
		t.Errorf("tracks: %+v", res.Release.Tracks)
	}
	if res.Release.Color != "Red" {
		t.Errorf("color: %q", res.Release.Color)
	}
}

const searchNoFormatJSON = `{"pagination":{"items":1},"results":[{"id":16144133,"type":"release","title":"Toto - Toto IV","country":"US","year":"2020","thumb":"https://i.discogs.com/thumb.jpg","cover_image":"https://i.discogs.com/cover.jpg","resource_url":"https://api.discogs.com/releases/16144133"}]}`

const detailNoColorJSON = `{"id":16144133,"title":"Toto IV","year":2020,"country":"US","tracklist":[],"images":[],"formats":[{"name":"Vinyl","qty":"1","descriptions":["LP","Album","Reissue"]}]}`

func TestFormatFallbackFromDetail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/releases/") {
			w.Write([]byte(detailNoColorJSON))
			return
		}
		w.Write([]byte(searchNoFormatJSON))
	}))
	t.Cleanup(srv.Close)
	dg := discogs.NewClient("tok", discogs.WithBaseURL(srv.URL), discogs.WithLimiter(discogs.NewLimiter(time.Millisecond)))
	s := NewLookupService(dg)
	res, err := s.Lookup(context.Background(), "19075801121", true)
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if res.Release == nil || res.Release.Format != "Vinyl, LP, Album, Reissue" {
		t.Fatalf("format fallback: %+v", res.Release)
	}
	if res.Release.Color != "" {
		t.Fatalf("color должен быть пуст: %q", res.Release.Color)
	}
}

func TestLookupWithoutTracksDoesNotCallDetail(t *testing.T) {
	s, hits := newService(t, searchJSON)
	res, err := s.Lookup(context.Background(), "19075801121", false)
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if res.Release == nil {
		t.Fatal("release nil")
	}
	if len(res.Release.Tracks) != 0 {
		t.Errorf("tracks не должны были загрузиться")
	}
	for _, h := range *hits {
		if strings.HasPrefix(h, "/releases/") {
			t.Errorf("детальный запрос не должен был выполниться: %v", *hits)
		}
	}
}

func TestLookupNotFound(t *testing.T) {
	s, _ := newService(t, `{"pagination":{"items":0},"results":[]}`)
	res, err := s.Lookup(context.Background(), "074643772810", false)
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if res.Release != nil {
		t.Errorf("ожидали nil release: %+v", res.Release)
	}
}

func TestLookupBadBarcode(t *testing.T) {
	s, _ := newService(t, searchJSON)
	if _, err := s.Lookup(context.Background(), "abc", false); err == nil {
		t.Fatal("ожидали ErrBadBarcode")
	}
}

func TestNormalizeBarcode(t *testing.T) {
	cases := map[string]string{
		"074643772810":    "074643772810",
		"9 07580 11211 9": "907580112119",
		"07-46-43":        "",
		"abc":             "",
	}
	for in, want := range cases {
		if got := NormalizeBarcode(in); got != want {
			t.Errorf("NormalizeBarcode(%q) = %q, want %q", in, got, want)
		}
	}
}
