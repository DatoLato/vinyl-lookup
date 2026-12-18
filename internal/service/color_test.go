package service

import (
	"testing"

	"github.com/datolato/vinyl-lookup/internal/provider/discogs"
)

func TestCollectColors(t *testing.T) {
	cases := []struct {
		name    string
		search  string
		formats []discogs.FormatInfo
		want    string
	}{
		{"из описаний полного релиза", "Vinyl, LP, Album, Reissue",
			[]discogs.FormatInfo{{Name: "Vinyl", Qty: "1", Text: "Red", Descriptions: []string{"LP", "Album", "Reissue", "180 g", "Red"}}},
			"Red"},
		{"сложная фактура целиком", "",
			[]discogs.FormatInfo{{Name: "Vinyl", Descriptions: []string{"LP", "Coke Bottle Clear"}}},
			"Coke Bottle Clear"},
		{"из формата поиска", "Vinyl, LP, Blue", nil, "Blue"},
		{"дедупликация", "Vinyl, Red",
			[]discogs.FormatInfo{{Name: "Vinyl", Descriptions: []string{"Red"}}},
			"Red"},
		{"несколько цветов", "Vinyl, LP",
			[]discogs.FormatInfo{{Name: "Vinyl", Descriptions: []string{"Red"}}, {Name: "Vinyl", Descriptions: []string{"Clear"}}},
			"Red / Clear"},
		{"без цвета", "Vinyl, LP, Album, Reissue",
			[]discogs.FormatInfo{{Name: "Vinyl", Descriptions: []string{"LP", "Album"}}},
			""},
	}
	for _, c := range cases {
		if got := collectColors(c.search, c.formats); got != c.want {
			t.Errorf("%s: collectColors = %q, want %q", c.name, got, c.want)
		}
	}
}
