package products

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) UpdateStock(ctx context.Context, audit *model.StockAudit) error {
	// TODO: изменить остаток и записать журнал ОДНОЙ транзакцией (слайд «Транзакция в Go: код заказа», L14).
	// 1. pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { … }): сам делает BEGIN, при ошибке из функции — ROLLBACK,
	//    иначе COMMIT. (Руками то же самое: r.pool.Begin(ctx), defer tx.Rollback(ctx), tx.Commit(ctx).)
	// 2. update products set stock = stock + $2, updated_at = now() where id = $1 returning stock → audit.StockAfter.
	//    Считает база, а не Go: читать остаток, прибавлять в программе и записывать назад нельзя.
	//    Нет товара — pgx.ErrNoRows; остаток ушёл бы ниже нуля — ошибка CHECK от базы, вернуть как есть.
	// 3. insert into stock_audit (product_id, type, delta, stock_after) … returning id, created_at → audit.ID и audit.CreatedAt.
	// Шаги 2–3 понадобятся и в ★ (UpdateStockBatch) — вынеси их в отдельную функцию, которой передаётся pgx.Tx.
	return errors.New("not implemented")
}
