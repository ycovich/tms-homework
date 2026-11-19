package http

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"market/internal/util/logger"
)

const (
	contentTypeHeader = "Content-Type"
	jsonMediaType     = "application/json"
)

type responder struct {
	log *slog.Logger
}

func (rs responder) writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set(contentTypeHeader, jsonMediaType)
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		rs.log.WarnContext(r.Context(), "write response", logger.KeyErr, err)
	}
}
