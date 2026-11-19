package service

import (
	"fmt"

	"market/internal/model"
)

const (
	MinPageSize = 1
	MaxPageSize = 100
	MaxPage     = 10_000
)

func CheckPage(page model.Page) error {
	if page.Number < 0 || page.Number >= MaxPage {
		return fmt.Errorf("page %d: %w", page.Number+1, &InvalidError{Field: FieldPage, Min: 1, Max: MaxPage})
	}

	if page.Size < MinPageSize || page.Size > MaxPageSize {
		return fmt.Errorf("page size %d: %w", page.Size,
			&InvalidError{Field: FieldPageSize, Min: MinPageSize, Max: MaxPageSize})
	}

	return nil
}
