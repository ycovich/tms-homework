# market

HTTP API для управления интернет-магазином: категории, товары, остатки на складе и отзывы.

Сейчас это панель одного администратора: пользователей, ролей и входа нет, администратор может всё.

## Что дальше

Запросы к одним и тем же данным могут приходить одновременно: несколько администраторов, несколько вкладок или терминалов.
В заготовке изменение остатков ещё небезопасно при одновременных запросах. Это исправляется в задании.

## Как запустить

Нужны Docker с Docker Compose и Go 1.25.

```sh
cp deploy/.env.example deploy/.env   # настройки и пароль базы, файл не попадает в git
make up                              # собрать образ и поднять market, PostgreSQL, Redis, MongoDB
curl localhost:8080/products
```

Для разработки — базы в Docker, сервис из исходников:

```sh
make deps    # только PostgreSQL, Redis и MongoDB
make run     # go run с переменными из deploy/.env
make lint    # golangci-lint
```

| Команда       | Что делает                                      |
|---------------|-------------------------------------------------|
| `make up`     | собрать образ и поднять всё                     |
| `make deps`   | поднять только базы                             |
| `make run`    | запустить сервис локально                       |
| `make logs`   | лог сервиса в Docker                            |
| `make down`   | остановить контейнеры (данные остаются в томах) |
| `make lint`   | проверить код                                   |
| `make build`  | собрать бинарник в `bin/`                       |

## Настройки (env)

| Переменная        | По умолчанию | Что это                                   |
|-------------------|--------------|-------------------------------------------|
| `HTTP_ADDR`       | `:8080`      | адрес HTTP-сервера                        |
| `DB_URL`          | —            | PostgreSQL, обязательно                   |
| `REDIS_URL`       | —            | Redis, обязательно                        |
| `CACHE_TTL`       | `1m`         | сколько карточка товара живёт в кэше      |
| `REVIEWS_STORAGE` | `postgres`   | где отзывы: `postgres` или `mongodb`      |
| `MONGO_URL`       | —            | MongoDB, нужен при `REVIEWS_STORAGE=mongodb` |
| `MONGO_DATABASE`  | `market`     | база в MongoDB                            |

## Как устроено

```
cmd/market            main: настройки → базы → миграции → сервисы → HTTP; плавная остановка
internal/api/http     HTTP: маршруты, разбор запроса, ответы, middleware (транспорты лежат в api/*: gRPC добавится рядом)
internal/service/*    бизнес-правила; каждый сервис объявляет interface нужного ему хранилища
internal/storage/postgres/*   SQL, один репозиторий на сущность и отчёты
internal/storage/mongodb/*    отзывы в MongoDB — те же методы, что у PostgreSQL
internal/cache/*      Redis: обёртка над репозиторием товаров
internal/model        сущности; types/* — строковые перечисления
internal/config       настройки из env
internal/util/*       логгер, деньги
schema/migrations     SQL-миграции goose, вшиты в бинарник
deploy                Docker Compose
```

Зависимости идут в одну сторону: `api/http → service → storage / cache → model`. Конкретные типы знает только
`main`: он решает, какое хранилище дать сервису. Правила каждого пакета — в его `readme/README.md`.

## Одновременные запросы: блокировки и уровни изоляции

Запросы к одним и тем же данным могут приходить одновременно. Ниже записано, чем должна быть защищена
каждая операция после исправления. Подробности, уровни изоляции и пример для двух терминалов `psql` — в
`internal/storage/postgres/readme/README.md`.

| Операция | Чем защищена | Что случилось бы без этого |
|---|---|---|
| `PATCH /products/{id}/stock` | один `UPDATE stock = stock + $2`: блокировка строки и пересчёт от нового значения | два списания прочитали бы один остаток, и товар продался бы дважды |
| остаток и журнал | одна транзакция | остаток изменился, а запись в журнале потерялась бы |
| `POST /stock-changes` | строки накладной блокируются в порядке `product_id` | две накладные с теми же товарами в разном порядке заблокировали бы друг друга (deadlock) |
| `GET /reports/stock` | транзакция `REPEATABLE READ` только для чтения: оба запроса читают один снимок | отчёт показал бы расхождение, которого нет, если между его запросами прошла продажа |
| миграции при старте | advisory lock | несколько копий сервиса применяли бы миграции одновременно |
| категории и товары | `UNIQUE`, внешние ключи, `CHECK` | дубликаты и «висячие» ссылки: правило записано в схеме, уровень изоляции не нужен |

Правило выбора: сначала назвать, какое правило данных защищаем, потом брать самое дешёвое средство. Ограничение в схеме,
затем атомарный `UPDATE`, затем порядок блокировок, затем снимок данных. `SERIALIZABLE` с повторами транзакций — только
когда ничего из этого не подходит: в `market` он не нужен.

## API

Тела запросов и ответов — JSON. Цена — в копейках (`"price": 129990` — это 1299,90).

| Метод и путь                          | Что делает                                                        |
|---------------------------------------|-------------------------------------------------------------------|
| `GET /healthz`                        | сервис жив                                                        |
| `POST /categories`                    | создать категорию `{"name"}`                                      |
| `GET /categories`                     | все категории                                                     |
| `GET /categories/{id}`                | одна категория                                                    |
| `PUT /categories/{id}`                | переименовать `{"name"}`                                          |
| `DELETE /categories/{id}`             | удалить; 409, если в ней есть товары                              |
| `POST /products`                      | создать товар `{"category_id", "name", "description", "price"}`   |
| `GET /products`                       | список: `?category_id=&sort=newest\|name\|price\|-price&page=&size=` |
| `GET /products/{id}`                  | один товар (через кэш)                                            |
| `PUT /products/{id}`                  | изменить товар, тело как при создании                             |
| `DELETE /products/{id}`               | удалить товар и его аудит остатков; отзывы — если они в PostgreSQL      |
| `PATCH /products/{id}/stock`          | изменить остаток `{"delta", "type": "receipt\|write_off\|correction"}`, запись попадает в аудит; 409, если остатка не хватает |
| `POST /stock-changes`                 | накладная: изменить остатки нескольких товаров одной транзакцией `{"type", "lines": [{"product_id", "delta"}]}`, до 50 строк; 404 или 409 — остатки не изменились |
| `POST /products/{id}/reviews`         | отзыв `{"author", "rating": 1..5, "comment"}`                     |
| `GET /products/{id}/reviews`          | отзывы товара: `?page=&size=`                                     |
| `DELETE /reviews/{id}`                | удалить отзыв                                                     |
| `GET /reports/stock`                  | сверка склада с журналом: `{"products", "units", "audit_units", "consistent"}` |

Ошибки: `{"error": "…"}` и статус — 400 (неверные данные), 404, 409 (уже есть, используется, не хватает остатка),
413, 415, 500.

```sh
curl -X POST localhost:8080/categories -H 'Content-Type: application/json' -d '{"name":"Ноутбуки"}'
curl -X POST localhost:8080/products -H 'Content-Type: application/json' \
     -d '{"category_id":1,"name":"MacBook Air","price":349900}'
curl -X PATCH localhost:8080/products/1/stock -H 'Content-Type: application/json' \
     -d '{"delta":10,"type":"receipt"}'
curl 'localhost:8080/products?sort=-price&size=5'
curl -X POST localhost:8080/stock-changes -H 'Content-Type: application/json' \
     -d '{"type":"receipt","lines":[{"product_id":1,"delta":5},{"product_id":2,"delta":3}]}'
curl localhost:8080/reports/stock
```
