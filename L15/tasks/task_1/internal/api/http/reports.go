package http

import (
	"context"
	"net/http"

	"market/internal/model"
)

type reportService interface {
	Stock(ctx context.Context) (*model.StockReport, error)
}

type stockReportResponse struct {
	Products   int   `json:"products"`
	Units      int64 `json:"units"`
	AuditUnits int64 `json:"audit_units"`
	Consistent bool  `json:"consistent"`
}

type reportHandler struct {
	service reportService
	respond responder
}

func (h *reportHandler) stock(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.Stock(r.Context())
	if err != nil {
		h.respond.writeError(w, r, err)

		return
	}

	h.respond.writeJSON(w, r, http.StatusOK, stockReportResponse{
		Products:   report.Products,
		Units:      report.Units,
		AuditUnits: report.AuditUnits,
		Consistent: report.Units == report.AuditUnits,
	})
}
