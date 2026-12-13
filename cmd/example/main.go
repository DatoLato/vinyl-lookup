// Пример: поиск пластинки в Discogs по штрих-коду или cat#.
//
//	DISCOGS_TOKEN=xxx go run ./cmd/example -barcode 19075801121
//	DISCOGS_TOKEN=xxx go run ./cmd/example -catno "FC 37728" -artist Toto
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/datolato/vinyl-lookup/internal/provider/discogs"
)

func main() {
	barcode := flag.String("barcode", "", "штрих-код с конверта")
	catno := flag.String("catno", "", "каталожный номер лейбла")
	artist := flag.String("artist", "", "исполнитель")
	title := flag.String("title", "", "название релиза")
	token := flag.String("discogs-token", os.Getenv("DISCOGS_TOKEN"), "персональный токен Discogs")
	flag.Parse()

	if *token == "" {
		fmt.Fprintln(os.Stderr, "токен не задан: -discogs-token или переменная DISCOGS_TOKEN")
		os.Exit(2)
	}
	if *barcode == "" && *catno == "" && (*artist == "" || *title == "") {
		fmt.Fprintln(os.Stderr, "укажите -barcode, -catno или -artist вместе с -title")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	dg := discogs.NewClient(*token)
	res, err := dg.Search(ctx, discogs.SearchParams{
		Artist: *artist, ReleaseTitle: *title, Barcode: *barcode, Catno: *catno, PerPage: 5,
	})
	switch {
	case err == discogs.ErrNotFound:
		fmt.Println("ничего не найдено")
		os.Exit(0)
	case err != nil:
		fmt.Fprintf(os.Stderr, "discogs: %v\n", err)
		os.Exit(1)
	}

	for _, r := range res {
		b, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(b))
	}
}
