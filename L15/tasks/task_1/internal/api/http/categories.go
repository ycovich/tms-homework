package http

import (
	"context"
	"net/http"
	"time"

	"market/internal/model"
)

type categoryService interface {
	Create(ctx context.Context, category *model.Category) error
	ByID(ctx context.Context, categoryID int64) (*model.Category, error)
	List(ctx context.Context) ([]model.Category, error)
	Rename(ctx context.Context, category *model.Category) error
	Delete(ctx context.Context, categoryID int64) error
}

type categoryRequest struct {
	Name string `json:"name"`
}

type categoryResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type categoryListResponse struct {
	Categories []categoryResponse `json:"categories"`
}

type categoryHandler struct {
	service categoryService
	respond responder
}

func newCategoryResponse(category *model.Category) categoryResponse {
	return categoryResponse{ID: category.ID, Name: category.Name, CreatedAt: category.CreatedAt.UTC()}
}

func (h *categoryHandler) create(w http.ResponseWriter, r *http.Request) {
	var request categoryRequest
	if err := decodeJSON(w, r, &request); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	category := model.Category{Name: request.Name}
	if err := h.service.Create(r.Context(), &category); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusCreated, newCategoryResponse(&category))
}

func (h *categoryHandler) list(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.List(r.Context())
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	response := categoryListResponse{Categories: make([]categoryResponse, 0, len(categories))}
	for i := range categories {
		response.Categories = append(response.Categories, newCategoryResponse(&categories[i]))
	}

	h.respond.writeJSON(w, r, http.StatusOK, response)
}

func (h *categoryHandler) byID(w http.ResponseWriter, r *http.Request) {
	categoryID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	category, err := h.service.ByID(r.Context(), categoryID)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusOK, newCategoryResponse(category))
}

func (h *categoryHandler) rename(w http.ResponseWriter, r *http.Request) {
	categoryID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	var request categoryRequest
	if err = decodeJSON(w, r, &request); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	category := model.Category{ID: categoryID, Name: request.Name}
	if err = h.service.Rename(r.Context(), &category); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusOK, newCategoryResponse(&category))
}

func (h *categoryHandler) delete(w http.ResponseWriter, r *http.Request) {
	categoryID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	if err = h.service.Delete(r.Context(), categoryID); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
