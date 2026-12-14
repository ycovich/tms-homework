package task1

import (
	"context"
	"net/http"
)

type Payment struct {
	UserID   string `json:"user_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type Receipt struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type Charger interface {
	Charge(ctx context.Context, p Payment) (Receipt, error)
}

func NewHandler(ch Charger) http.Handler {
	return http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
}
