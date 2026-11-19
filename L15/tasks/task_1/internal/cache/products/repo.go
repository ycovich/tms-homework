package products

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"market/internal/model"

	"github.com/redis/go-redis/v9"
)

const (
	keyPrefix   = "product:v1:"
	decimalBase = 10
)

type repo interface {
	Create(ctx context.Context, product *model.Product) error
	ByID(ctx context.Context, productID int64) (*model.Product, error)
	List(ctx context.Context, filter model.ProductFilter) ([]model.Product, int, error)
	Update(ctx context.Context, product *model.Product) error
	Delete(ctx context.Context, productID int64) error
	UpdateStock(ctx context.Context, audit *model.StockAudit) error
	UpdateStockBatch(ctx context.Context, audits []model.StockAudit) error
}

type Repo struct {
	next   repo
	client *redis.Client
	ttl    time.Duration
	log    *slog.Logger
}

func New(next repo, client *redis.Client, ttl time.Duration, log *slog.Logger) *Repo {
	return &Repo{next: next, client: client, ttl: ttl, log: log}
}

func key(productID int64) string {
	return keyPrefix + strconv.FormatInt(productID, decimalBase)
}
