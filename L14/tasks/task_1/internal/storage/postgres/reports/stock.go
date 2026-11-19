package reports

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) Stock(ctx context.Context) (*model.StockReport, error) {
	// TODO (★★★): отчёт по складу на одном снимке данных (слайды «Уровни изоляции в PostgreSQL» и «Repeatable Read», приложение L13).
	// 1. pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error { … }).
	// 2. select count(*), coalesce(sum(stock), 0) from products → Products, Units.
	// 3. select coalesce(sum(delta), 0) from stock_audit → AuditUnits.
	// Оба запроса — через tx: между ними склад не должен «поплыть».
	return nil, errors.New("not implemented")
}
