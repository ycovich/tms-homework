package http

import (
	"net/http"

	"market/internal/model"
	"market/internal/model/types/stock/change"
)

type stockLineRequest struct {
	ProductID int64 `json:"product_id"`
	Delta     int   `json:"delta"`
}

type stockBatchRequest struct {
	Type  change.Type        `json:"type"`
	Lines []stockLineRequest `json:"lines"`
}

type stockBatchResponse struct {
	Changes []stockAuditResponse `json:"changes"`
}

func (h *productHandler) updateStockBatch(w http.ResponseWriter, r *http.Request) {
	var request stockBatchRequest
	if err := decodeJSON(w, r, &request); err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	lines := make([]model.StockLine, 0, len(request.Lines))
	for _, line := range request.Lines {
		lines = append(lines, model.StockLine{ProductID: line.ProductID, Delta: line.Delta})
	}

	audits, err := h.service.UpdateStockBatch(r.Context(), request.Type, lines)
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	response := stockBatchResponse{Changes: make([]stockAuditResponse, 0, len(audits))}
	for i := range audits {
		response.Changes = append(response.Changes, newStockAuditResponse(&audits[i]))
	}

	h.respond.writeJSON(w, r, http.StatusOK, response)
}
