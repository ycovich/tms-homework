package http

import (
	"context"
	"net/http"
	"time"

	"market/internal/model"

	"github.com/google/uuid"
)

type reviewService interface {
	Add(ctx context.Context, review *model.Review) error
	ByProduct(ctx context.Context, productID int64, page model.Page) ([]model.Review, int, error)
	Delete(ctx context.Context, reviewID uuid.UUID) error
}

type reviewRequest struct {
	Author  string `json:"author"`
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

type reviewResponse struct {
	ID        uuid.UUID `json:"id"`
	ProductID int64     `json:"product_id"`
	Author    string    `json:"author"`
	Rating    int       `json:"rating"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

type reviewListResponse struct {
	Reviews []reviewResponse `json:"reviews"`
	Total   int              `json:"total"`
	Page    int              `json:"page"`
	Size    int              `json:"size"`
}

type reviewHandler struct {
	service reviewService
	respond responder
}

func newReviewResponse(review *model.Review) reviewResponse {
	return reviewResponse{
		ID:        review.ID,
		ProductID: review.ProductID,
		Author:    review.Author,
		Rating:    review.Rating,
		Comment:   review.Comment,
		CreatedAt: review.CreatedAt.UTC(),
	}
}

func (h *reviewHandler) add(w http.ResponseWriter, r *http.Request) {
	productID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	var request reviewRequest
	if err = decodeJSON(w, r, &request); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	review := model.Review{ProductID: productID, Author: request.Author, Rating: request.Rating, Comment: request.Comment}
	if err = h.service.Add(r.Context(), &review); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusCreated, newReviewResponse(&review))
}

func (h *reviewHandler) byProduct(w http.ResponseWriter, r *http.Request) {
	productID, err := pathID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	page, err := pageFrom(r.URL.Query())
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	reviews, total, err := h.service.ByProduct(r.Context(), productID, page)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	response := reviewListResponse{
		Reviews: make([]reviewResponse, 0, len(reviews)),
		Total:   total,
		Page:    page.Number + 1,
		Size:    page.Size,
	}

	for i := range reviews {
		response.Reviews = append(response.Reviews, newReviewResponse(&reviews[i]))
	}

	h.respond.writeJSON(w, r, http.StatusOK, response)
}

func (h *reviewHandler) delete(w http.ResponseWriter, r *http.Request) {
	reviewID, err := pathUUID(r)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	if err = h.service.Delete(r.Context(), reviewID); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
