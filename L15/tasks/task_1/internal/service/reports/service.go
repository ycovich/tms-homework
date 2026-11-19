package reports

import (
	"context"

	"market/internal/model"
)

type repo interface {
	Stock(ctx context.Context) (*model.StockReport, error)
}

type Service struct {
	repo repo
}

func New(repo repo) *Service {
	return &Service{repo: repo}
}
