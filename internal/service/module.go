// Package service — слой бизнес-логики. Сюда попадают правила каталогизации,
// провайдер держит только транспорт к Discogs.
package service

import "github.com/datolato/vinyl-lookup/internal/provider/discogs"

// Module — корень слоя сервисов: собирает все сервисы модуля.
type Module struct {
	Lookup *LookupService
}

// NewModule собирает Module поверх переданных провайдеров.
func NewModule(dg *discogs.Client) *Module {
	return &Module{Lookup: NewLookupService(dg)}
}
