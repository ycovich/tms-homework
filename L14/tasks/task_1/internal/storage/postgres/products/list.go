package products

import (
	"context"
	"errors"

	"market/internal/model"
	"market/internal/model/types/sorting"
)

func (r *Repo) List(ctx context.Context, filter model.ProductFilter) ([]model.Product, int, error) {
	// TODO: страница товаров и общее число.
	// 1. Условие: все категории, если filter.CategoryID == 0, иначе одна: ($1::bigint = 0 or category_id = $1).
	// 2. total — отдельный select count(*) с тем же условием (r.pool.QueryRow + Scan).
	// 3. Страница: то же условие, order by из orderBy ниже, limit и offset (filter.Page.Size и filter.Page.Offset()).
	//    Все значения — плейсхолдерами $1, $2, …; текст запроса, кроме order by, — константа.
	// 4. r.pool.Query и pgx.CollectRows (или руками: defer rows.Close(), цикл Next + scan(rows), rows.Err()).
	//    Пусто — пустой, не nil slice.
	return nil, 0, errors.New("not implemented")
}

func orderBy(sort sorting.Type) string {
	// TODO: белый список через switch по sorting.Type (слайд «Что плейсхолдером не передать: имя столбца», L14):
	//   sorting.Name      → "name, id"
	//   sorting.PriceAsc  → "price, id"
	//   sorting.PriceDesc → "price desc, id"
	//   остальное (и sorting.Newest, и любая чужая строка) → "created_at desc, id desc"
	// В SQL попадает только строка из этого списка, ввод пользователя — никогда.
	return ""
}
