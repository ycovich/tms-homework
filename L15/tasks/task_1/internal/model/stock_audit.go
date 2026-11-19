package model

import (
	"time"

	"market/internal/model/types/stock/change"
)

type StockAudit struct {
	ID         int64
	ProductID  int64
	Type       change.Type
	Delta      int
	StockAfter int
	CreatedAt  time.Time
}
