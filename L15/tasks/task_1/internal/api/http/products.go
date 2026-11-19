package http

import (
	"context"
	"net/http"
	"time"

	"market/internal/model"
	"market/internal/model/types/sorting"
	"market/internal/model/types/stock/change"
	"market/internal/util/money"
)

const (
	categoryIDQuery = "category_id"
	sortQuery       = "sort"
)

type productService interface {
	Create(ctx context.Context, product *model.Product) error
	ByID(ctx context.Context, productID int64) (*model.Product, error)
	List(ctx context.Context, filter model.ProductFilter) ([]model.Product, int, error)
	Update(ctx context.Context, product *model.Product) error
	Delete(ctx context.Context, productID int64) error
	UpdateStock(
		ctx context.Context,
		productID int64,
		changeType change.Type,
		delta int,
	) (*model.StockAudit, error)
	UpdateStockBatch(ctx context.Context, changeType change.Type, lines []model.StockLine) ([]model.StockAudit, error)
}

type productRequest struct {
	CategoryID  int64        `json:"category_id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Price       money.Amount `json:"price"`
}

type productResponse struct {
	ID          int64        `json:"id"`
	CategoryID  int64        `json:"category_id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Price       money.Amount `json:"price"`
	Stock       int          `json:"stock"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type productListResponse struct {
	Products []productResponse `json:"products"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	Size     int               `json:"size"`
}

type stockRequest struct {
	Delta int         `json:"delta"`
	Type  change.Type `json:"type"`
}

type stockAuditResponse struct {
	ID         int64       `json:"id"`
	ProductID  int64       `json:"product_id"`
	Type       change.Type `json:"type"`
	Delta      int         `json:"delta"`
	StockAfter int         `json:"stock_after"`
	CreatedAt  time.Time   `json:"created_at"`
}

func newStockAuditResponse(audit *model.StockAudit) stockAuditResponse {
	return stockAuditResponse{
		ID:         audit.ID,
		ProductID:  audit.ProductID,
		Type:       audit.Type,
		Delta:      audit.Delta,
		StockAfter: audit.StockAfter,
		CreatedAt:  audit.CreatedAt.UTC(),
	}
}

type productHandler struct {
	service productService
	respond responder
}

func (request *productRequest) product(productID int64) model.Product {
	return model.Product{
		ID:          productID,
		CategoryID:  request.CategoryID,
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
	}
}

func newProductResponse(product *model.Product) productResponse {
	return productResponse{
		ID:          product.ID,
		CategoryID:  product.CategoryID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		CreatedAt:   product.CreatedAt.UTC(),
		UpdatedAt:   product.UpdatedAt.UTC(),
	}
}

func (h *productHandler) create(w http.ResponseWriter, r *http.Request) {
	var request productRequest
	if err := decodeJSON(w, r, &request); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	product := request.product(0)
	if err := h.service.Create(r.Context(), &product); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusCreated, newProductResponse(&product))
}

func (h *productHandler) list(w http.ResponseWriter, r *http.Request) {
	filter, err := productFilter(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	products, total, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	response := productListResponse{
		Products: make([]productResponse, 0, len(products)),
		Total:    total,
		Page:     filter.Page.Number + 1,
		Size:     filter.Page.Size,
	}

	for i := range products {
		response.Products = append(response.Products, newProductResponse(&products[i]))
	}

	h.respond.writeJSON(w, r, http.StatusOK, response)
}

func (h *productHandler) byID(w http.ResponseWriter, r *http.Request) {
	productID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	product, err := h.service.ByID(r.Context(), productID)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusOK, newProductResponse(product))
}

func (h *productHandler) update(w http.ResponseWriter, r *http.Request) {
	productID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	var request productRequest
	if err = decodeJSON(w, r, &request); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	product := request.product(productID)
	if err = h.service.Update(r.Context(), &product); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusOK, newProductResponse(&product))
}

func (h *productHandler) delete(w http.ResponseWriter, r *http.Request) {
	productID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	if err = h.service.Delete(r.Context(), productID); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *productHandler) updateStock(w http.ResponseWriter, r *http.Request) {
	productID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	var request stockRequest
	if err = decodeJSON(w, r, &request); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	audit, err := h.service.UpdateStock(r.Context(), productID, request.Type, request.Delta)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusOK, newStockAuditResponse(audit))
}

func productFilter(r *http.Request) (model.ProductFilter, error) {
	query := r.URL.Query()

	categoryID, err := queryInt64(query, categoryIDQuery, 0)
	if err != nil {
		return model.ProductFilter{}, err
	}

	page, err := pageFrom(query)
	if err != nil {
		return model.ProductFilter{}, err
	}

	return model.ProductFilter{
		CategoryID: categoryID,
		Sort:       sorting.Type(query.Get(sortQuery)),
		Page:       page,
	}, nil
}
