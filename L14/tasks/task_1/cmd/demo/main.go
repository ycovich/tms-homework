package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"market/internal/model"
	"market/internal/model/types/sorting"
	"market/internal/model/types/stock/change"
	"market/internal/storage/postgres"
	"market/internal/storage/postgres/categories"
	"market/internal/storage/postgres/products"
	"market/internal/storage/postgres/reports"
	"market/internal/util/money"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := postgres.Connect(ctx, os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err = postgres.Migrate(ctx, pool); err != nil {
		log.Fatal(err)
	}

	categoryRepo := categories.New(pool)
	productRepo := products.New(pool)

	category := &model.Category{Name: fmt.Sprintf("Демо %s", time.Now().Format("15:04:05.000"))}
	must("categories.Create", categoryRepo.Create(ctx, category))
	fmt.Printf("создана категория: %+v\n", *category)

	for i, name := range []string{"Чайник", "Кружка", "Нож"} {
		product := &model.Product{CategoryID: category.ID, Name: name, Price: money.Amount(59000 + 10000*i)}
		must("products.Create", productRepo.Create(ctx, product))
		fmt.Printf("создан товар: %+v\n", *product)

		audit := &model.StockAudit{ProductID: product.ID, Type: change.Receipt, Delta: 10 * (i + 1)}
		must("products.UpdateStock", productRepo.UpdateStock(ctx, audit))
		fmt.Printf("приход: остаток %d, запись журнала %d\n", audit.StockAfter, audit.ID)
	}

	filter := model.ProductFilter{CategoryID: category.ID, Sort: sorting.PriceDesc, Page: model.Page{Number: 0, Size: 2}}
	list, total, err := productRepo.List(ctx, filter)
	must("products.List", err)
	fmt.Printf("страница 0 по 2 из %d, по цене по убыванию:\n", total)

	for _, product := range list {
		fmt.Printf("  %d %s %d, остаток %d\n", product.ID, product.Name, product.Price, product.Stock)
	}

	filter.Sort = "price; drop table products"
	list, total, err = productRepo.List(ctx, filter)
	must("products.List (чужая сортировка)", err)
	fmt.Printf("сортировка с подвохом: строк %d из %d, таблица на месте\n", len(list), total)

	audit := &model.StockAudit{ProductID: list[0].ID, Type: change.WriteOff, Delta: -1000}
	err = productRepo.UpdateStock(ctx, audit)
	fmt.Println("списать 1000 штук:", err, "| нехватка остатка:", postgres.IsNegativeStock(err))

	err = categoryRepo.Delete(ctx, category.ID)
	fmt.Println("удалить категорию с товарами:", postgres.IsForeignKeyViolation(err))

	_, err = productRepo.ByID(ctx, 0)
	fmt.Println("товара 0 нет:", postgres.IsNotFound(err))

	audits := []model.StockAudit{
		{ProductID: list[0].ID, Type: change.Receipt, Delta: 5},
		{ProductID: list[1].ID, Type: change.WriteOff, Delta: -1},
	}
	optional("★ products.UpdateStockBatch", productRepo.UpdateStockBatch(ctx, audits))

	report, err := reports.New(pool).Stock(ctx)
	optional("★★★ reports.Stock", err)

	if err == nil {
		fmt.Printf("отчёт: товаров %d, штук %d, по журналу %d\n", report.Products, report.Units, report.AuditUnits)
	}
}

func must(what string, err error) {
	if err != nil {
		log.Fatalf("%s: %v", what, err)
	}
}

func optional(what string, err error) {
	if err != nil {
		fmt.Printf("%s: %v\n", what, err)

		return
	}

	fmt.Printf("%s: готово\n", what)
}
