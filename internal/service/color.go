package service

import (
	"strings"
	"unicode"

	"github.com/datolato/vinyl-lookup/internal/provider/discogs"
)

// colorWords — слова, по которым в описаниях формата Discogs определяется
// цвет/фактура винила. Описание целиком ("Opaque Red", "Coke Bottle Clear",
// "Blue Marble") считается цветом, если содержит хотя бы одно из слов.
var colorWords = map[string]struct{}{
	"red": {}, "blue": {}, "green": {}, "yellow": {}, "white": {},
	"black": {}, "clear": {}, "transparent": {}, "translucent": {},
	"opaque": {}, "purple": {}, "violet": {}, "orange": {}, "pink": {},
	"brown": {}, "grey": {}, "gray": {}, "gold": {}, "golden": {},
	"silver": {}, "bronze": {}, "magenta": {}, "turquoise": {}, "teal": {},
	"aqua": {}, "lime": {}, "amber": {}, "rose": {}, "maroon": {},
	"burgundy": {}, "navy": {}, "crimson": {}, "ivory": {}, "bone": {},
	"cream": {}, "beige": {}, "peach": {}, "lavender": {},
	// фактура и вид носителя, полезные в каталоге
	"marbled": {}, "marble": {}, "splatter": {}, "swirl": {},
	"swirled": {}, "speckled": {}, "glow": {}, "etched": {},
	"multicolor": {}, "multicolour": {}, "colored": {}, "coloured": {},
	"picture": {},
}

// collectColors собирает цвета/варианты винила из формата поиска и полных
// форматов релиза. Кандидаты — элементы формата поиска и описания форматов
// Discogs; дубликаты схлопываются, порядок появления сохраняется.
// Пустая строка — цвет не указан (обычный чёрный).
func collectColors(searchFormat string, formats []discogs.FormatInfo) string {
	var found []string
	seen := map[string]struct{}{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" || !looksLikeColor(s) {
			return
		}
		key := strings.ToLower(s)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		found = append(found, s)
	}
	for _, part := range strings.Split(searchFormat, ",") {
		add(part)
	}
	for _, f := range formats {
		add(f.Text)
		for _, d := range f.Descriptions {
			add(d)
		}
	}
	return strings.Join(found, " / ")
}

// looksLikeColor — в строке есть хотя бы одно «цветное» слово.
func looksLikeColor(s string) bool {
	for _, w := range splitWords(s) {
		if _, ok := colorWords[w]; ok {
			return true
		}
	}
	return false
}

// splitWords разбивает строку на слова из латинских букв в нижнем регистре.
func splitWords(s string) []string {
	var out []string
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		} else if b.Len() > 0 {
			out = append(out, b.String())
			b.Reset()
		}
	}
	if b.Len() > 0 {
		out = append(out, b.String())
	}
	return out
}

// formatFromDetail собирает строку формата из полного релиза — резерв,
// когда поиск Discogs вернул пустой массив format.
func formatFromDetail(formats []discogs.FormatInfo) string {
	var parts []string
	seen := map[string]struct{}{}
	for _, f := range formats {
		for _, p := range append([]string{f.Name}, f.Descriptions...) {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			key := strings.ToLower(p)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, ", ")
}
