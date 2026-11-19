package products

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"market/internal/model"
	"market/internal/model/types/sorting"
	"market/internal/service"
	"market/internal/util/money"
)

const (
	MinNameLength        = 1
	MaxNameLength        = 200
	MaxDescriptionLength = 2000
	MaxStockDelta        = 100_000
	MaxStockLines        = 50
)

type repo interface {
	Create(ctx context.Context, product *model.Product) error
	ByID(ctx context.Context, productID int64) (*model.Product, error)
	List(ctx context.Context, filter model.ProductFilter) ([]model.Product, int, error)
	Update(ctx context.Context, product *model.Product) error
	Delete(ctx context.Context, productID int64) error
	UpdateStock(ctx context.Context, audit *model.StockAudit) error
	UpdateStockBatch(ctx context.Context, audits []model.StockAudit) error
}

type Service struct {
	repo repo
}

func New(repo repo) *Service {
	return &Service{repo: repo}
}

func normalize(product *model.Product) error {
	product.Name = strings.Join(strings.Fields(product.Name), " ")
	product.Description = strings.TrimSpace(product.Description)

	if length := utf8.RuneCountInString(product.Name); length < MinNameLength || length > MaxNameLength {
		return fmt.Errorf("product name %q: %w", product.Name,
			&service.InvalidError{Field: service.FieldProductName, Min: MinNameLength, Max: MaxNameLength})
	}

	if utf8.RuneCountInString(product.Description) > MaxDescriptionLength {
		return fmt.Errorf("product description: %w",
			&service.InvalidError{Field: service.FieldProductDescription, Max: MaxDescriptionLength})
	}

	if product.Price < 1 || product.Price > money.Max {
		return fmt.Errorf("product price %d: %w", product.Price,
			&service.InvalidError{Field: service.FieldPrice, Min: 1, Max: int(money.Max)})
	}

	return nil
}

func knownSort(sort sorting.Type) bool {
	switch sort {
	case sorting.Newest, sorting.Name, sorting.PriceAsc, sorting.PriceDesc:
		return true
	default:
		return false
	}
}
