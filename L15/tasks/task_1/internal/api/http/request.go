package http

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strconv"

	"market/internal/model"

	"github.com/google/uuid"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	pageQuery       = "page"
	pageSizeQuery   = "size"
	maxBodyBytes    = 1 << 20
	idParam         = "id"
	decimalBase     = 10
	int64Bits       = 64
)

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get(contentTypeHeader)); err != nil || mediaType != jsonMediaType {
		return errUnsupportedMediaType
	}

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(dst); err != nil {
		return fmt.Errorf("%w: %w", errInvalidJSON, err)
	}

	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(idParam), decimalBase, int64Bits)
	if err != nil || id <= 0 {
		return 0, errInvalidID
	}

	return id, nil
}

func queryInt(query url.Values, name string, fallback int) (int, error) {
	raw := query.Get(name)
	if raw == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%w %s: %w", errInvalidQuery, name, err)
	}

	return value, nil
}

func queryInt64(query url.Values, name string, fallback int64) (int64, error) {
	raw := query.Get(name)
	if raw == "" {
		return fallback, nil
	}

	value, err := strconv.ParseInt(raw, decimalBase, int64Bits)
	if err != nil {
		return 0, fmt.Errorf("%w %s: %w", errInvalidQuery, name, err)
	}

	return value, nil
}

func pathUUID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(idParam))
	if err != nil {
		return uuid.Nil, errInvalidID
	}

	return id, nil
}

func pageFrom(query url.Values) (model.Page, error) {
	page, err := queryInt(query, pageQuery, defaultPage)
	if err != nil {
		return model.Page{}, err
	}

	size, err := queryInt(query, pageSizeQuery, defaultPageSize)
	if err != nil {
		return model.Page{}, err
	}

	return model.Page{Number: page - 1, Size: size}, nil
}
