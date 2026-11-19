package http

import (
	"context"
	"errors"
	"net/http"

	"market/internal/service"
	"market/internal/util/logger"
)

const (
	internalErrorText = "internal error"
	bodyTooLargeText  = "body too large"
	timeoutText       = "request timed out"
)

var (
	errInvalidID            = errors.New("invalid id")
	errInvalidJSON          = errors.New("invalid JSON body")
	errInvalidQuery         = errors.New("invalid query parameter")
	errUnsupportedMediaType = errors.New("content type must be " + jsonMediaType)
)

type errorResponse struct {
	Error string `json:"error"`
}

func (rs responder) writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, text := mapError(err)
	if status == http.StatusInternalServerError && !errors.Is(err, context.Canceled) {
		rs.log.ErrorContext(r.Context(), "request failed", logger.KeyErr, err)
	}

	rs.writeJSON(w, r, status, errorResponse{Error: text})
}

func mapError(err error) (int, string) {
	var (
		invalid  *service.InvalidError
		tooLarge *http.MaxBytesError
	)

	switch {
	case errors.As(err, &invalid):
		return http.StatusBadRequest, invalid.Error()
	case errors.As(err, &tooLarge):
		return http.StatusRequestEntityTooLarge, bodyTooLargeText
	case errors.Is(err, errInvalidID), errors.Is(err, errInvalidJSON), errors.Is(err, errInvalidQuery):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, errUnsupportedMediaType):
		return http.StatusUnsupportedMediaType, errUnsupportedMediaType.Error()
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound, service.ErrNotFound.Error()
	case errors.Is(err, service.ErrAlreadyExists):
		return http.StatusConflict, service.ErrAlreadyExists.Error()
	case errors.Is(err, service.ErrInUse):
		return http.StatusConflict, service.ErrInUse.Error()
	case errors.Is(err, service.ErrInsufficientStock):
		return http.StatusConflict, service.ErrInsufficientStock.Error()
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable, timeoutText
	default:
		return http.StatusInternalServerError, internalErrorText
	}
}
