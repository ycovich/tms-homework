package products

import (
	"context"
	"errors"

	"market/internal/model"
)

func (r *Repo) UpdateStockBatch(ctx context.Context, audits []model.StockAudit) error {
	// TODO (★): изменить остатки нескольких товаров одной транзакцией.
	// 1. Отсортировать audits по ProductID: строки блокируются в порядке id, иначе две встречные накладные
	//    дождутся друг друга и PostgreSQL оборвёт одну с deadlock (код 40P01).
	// 2. В одной транзакции для каждой строки — те же два шага, что в UpdateStock.
	// 3. Одна строка не прошла — откатить всё и вернуть ошибку, обернув её: fmt.Errorf("product %d: %w", …).
	//    IsNotFound и IsNegativeStock должны продолжать работать через обёртку.
	return errors.New("not implemented")
}
