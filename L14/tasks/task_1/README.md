# market — слой хранилища (заготовка L14)

Модуль `market`: слой хранилища «Маркета» на pgx (пул `pgxpool`). Условие — в `task.md` в папке задания репозитория курса; при
проверке тесты вызывают репозитории напрямую.

## Как запустить

```bash
cp .env.example .env     # пароль и адрес базы
make db                  # PostgreSQL 18 в Docker: порт 5435, пользователь и база market
go vet ./...             # заготовка собирается и с заглушками
make demo                # запускает демонстрацию слоя хранилища
make down                # остановить базу
```

`make demo` читает адрес из `.env`. Без `make`:

```bash
export DB_URL='postgres://market:market@127.0.0.1:5435/market?sslmode=disable'
go run ./cmd/demo
```

Демо останавливается на первой ошибке базового шага. Если метод ещё не написан, заглушка возвращает
`not implemented`. После реализации базовых методов каждый успешный запуск создаёт новую категорию с именем
по текущему времени. Незаконченные ★ и ★★★ не останавливают демо.

## Что лежит где

| Путь | Что там |
|---|---|
| `schema/migrations` | миграции goose (`-- +goose Up` и `-- +goose Down`): `categories`, `products`, `stock_audit`, индексы |
| `internal/model` | модель: `Category`, `Product`, `ProductFilter`, `Page`, `StockAudit`, `StockReport`; виды сортировки и изменения остатка |
| `internal/util/money` | `money.Amount` — цена в копейках |
| `internal/storage/postgres` | `Connect` (твоё), `Migrate` (готово), `IsNotFound`, `IsUniqueViolation`, `IsForeignKeyViolation`, `IsNegativeStock` (готово) |
| `internal/storage/postgres/categories` | репозиторий категорий |
| `internal/storage/postgres/products` | репозиторий товаров, `UpdateStock`, ★ `UpdateStockBatch` |
| `internal/storage/postgres/reports` | ★★★ отчёт по складу |
| `cmd/demo` | демо: последовательно вызывает методы и печатает результаты |

Методы, которые нужно написать, — заглушки с комментарием `TODO` и `return errors.New("not implemented")`. Остальное
готово и менять его не нужно.

## Связь с проектом market

Это тот же слой, что в живом проекте `market` (его разбирают на лекции L15): та же раскладка по `package`, те же сигнатуры, тексты
запросов и драйвер — `pgxpool` и pgx. В проекте `market` миграции goose содержат только `Up`; здесь добавлен и `Down`,
чтобы базу можно было откатить.
