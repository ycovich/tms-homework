package model

import (
	"time"

	"market/internal/model/types/sorting"
	"market/internal/util/money"
)

type Product struct {
	ID          int64
	CategoryID  int64
	Name        string
	Description string
	Price       money.Amount
	Stock       int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ProductFilter struct {
	CategoryID int64
	Sort       sorting.Type
	Page       Page
}
