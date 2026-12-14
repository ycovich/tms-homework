# L19 · Конвертер валют по gRPC

Другой сервис передаёт сумму и пару валют, а конвертер возвращает пересчитанную сумму и курс. Суммы хранятся целыми числами в минимальных единицах валюты. Например, `10000` PLN — это 100 злотых.

Около 2 часов на базу. Без ★ зачёт полный.

## Что сдать

Скопируй файлы заготовки в `L19/task_1/`. Сохрани `module task1`, `go 1.25`, зависимости в `go.mod` и `go.sum`. Контракт сервиса в `proto/currency/v1/currency.proto` и сгенерированный Go в `gen/currency/v1/` уже готовы.

В базе работай в `server.go`, для ★ — в `client.go`. Оба файла используют `package task1`. Импорт сгенерированного кода — `currencyv1 "task1/gen/currency/v1"`.

## База

### 1. Посчитай сумму в `Convert`

Встрой сгенерированный тип в `Server` значением.

```go
type Server struct {
	currencyv1.UnimplementedCurrencyServiceServer
}

func (s *Server) Convert(ctx context.Context, req *currencyv1.ConvertRequest) (*currencyv1.ConvertResponse, error)
```

Проверяй запрос в таком порядке.

1. Если `req == nil`, сумма меньше или равна нулю или одна из валют равна `CURRENCY_UNSPECIFIED`, верни код `InvalidArgument` с текстом `bad request`.
2. Если валюты совпали, верни исходную сумму и курс `1`. В задании используются значения из `enum Currency` в заготовке.
3. Для остальных запросов найди пару в таблице. Направление важно. Например, для EUR → PLN строки в таблице нет.

| Из | В | Числитель `num` | Знаменатель `den` |
|---|---|---|---|
| PLN | EUR | 1 | 4 |
| PLN | USD | 1 | 4 |
| EUR | USD | 5 | 4 |

Заполни `converted_amount` через целочисленное `amount * num / den`, а `exchange_rate` через `float64(num) / float64(den)`. Например, при PLN → EUR сумма `10000` даёт `2500` и курс `0.25`. Сумма `10` даёт `2`, потому что целочисленное деление отбрасывает дробную часть. В задании `amount * num` помещается в `int64`.

Если пары нет, верни `NotFound` с текстом `pair not found`. Для обеих ошибок используй `status.Error` с кодом из `google.golang.org/grpc/codes`.

### 2. Запиши время вызова в `LogUnary`

```go
func LogUnary(log io.Writer) grpc.UnaryServerInterceptor
```

Unary interceptor — обёртка вокруг одного вызова gRPC. Засеки время перед `handler(ctx, req)`. После его завершения запиши в `log` полное имя метода (`info.FullMethod`), пробел, целое число миллисекунд и перевод строки. Число может быть нулём.

```text
/currency.v1.CurrencyService/Convert 0
```

Пиши одну строку и при успехе, и при ошибке метода. Если вызовы идут одновременно, выполняй записи в общий `log` по очереди. При `log == nil` пропусти запись. Ответ и ошибку метода верни как есть.

### 3. Запусти сервер через `Serve`

```go
func Serve(ctx context.Context, lis net.Listener, log io.Writer) error
```

1. Создай `grpc.Server` с `grpc.UnaryInterceptor(LogUnary(log))`.
2. Зарегистрируй `&Server{}` через `currencyv1.RegisterCurrencyServiceServer`. На том же сервере вызови `reflection.Register` из `google.golang.org/grpc/reflection`. Reflection позволяет подключённому клиенту узнать, какие сервисы и методы доступны.
3. Запусти сервер на переданном `lis`. Порт уже открыт.
4. При отмене `ctx` вызови `Stop` и верни `nil`. Так сервер завершится и при активном stream. Если сервер остановился с ошибкой слушателя до отмены контекста, верни эту ошибку.

## ★ Клиент `Demo`

```go
func Demo(ctx context.Context, target string, w io.Writer) error
```

`target` — адрес вида `127.0.0.1:50051`. Создай соединение через `grpc.NewClient` с `grpc.WithTransportCredentials(insecure.NewCredentials())` и закрой его перед выходом из функции.

Сделай два вызова `Convert` по очереди. На каждый создай свой `context.WithTimeout(ctx, 2*time.Second)` и вызови `cancel` после получения ответа.

1. Отправь `10000` PLN → EUR. При успехе запиши в `w` сумму и курс через пробел, затем перевод строки. При ошибке верни её сразу.
2. Отправь `-1` PLN → EUR. Если сервер вернул статус gRPC, запиши код и сообщение через пробел, затем перевод строки. Если ошибки вообще нет, верни ошибку из `Demo`. Если `status.FromError` не распознал статус, верни исходную ошибку. В обоих случаях оставь только первую строку.

Для сервера из базы вывод будет таким.

```text
2500 0.25
InvalidArgument bad request
```

Курс удобно печатать через `%g`. Проверка сверяет строки вывода. Двухсекундный timeout должен быть в коде.

## Проверь себя

Почему запрос с суммой `0` для EUR → PLN получает `InvalidArgument`, хотя этой пары нет в таблице?

<details>
<summary>Ответ</summary>

Проверка суммы идёт первой. До поиска курса этот запрос не дойдёт.

</details>
