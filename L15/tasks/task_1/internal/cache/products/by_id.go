package products

import (
	"context"
	"time"

	"market/internal/model"
	"market/internal/util/money"
)

type cachedProduct struct {
	ID          int64     `json:"id"`
	CategoryID  int64     `json:"category_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r *Repo) ByID(ctx context.Context, productID int64) (*model.Product, error) {
	return r.next.ByID(ctx, productID)
}

func toCached(product *model.Product) cachedProduct {
	return cachedProduct{
		ID:          product.ID,
		CategoryID:  product.CategoryID,
		Name:        product.Name,
		Description: product.Description,
		Price:       int64(product.Price),
		Stock:       product.Stock,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}
}

func (c *cachedProduct) product() *model.Product {
	return &model.Product{
		ID:          c.ID,
		CategoryID:  c.CategoryID,
		Name:        c.Name,
		Description: c.Description,
		Price:       money.Amount(c.Price),
		Stock:       c.Stock,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}
