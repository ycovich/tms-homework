# Общие помощники для скриптов самопроверки. Подключается через source, сам не запускается.
# Запускать скрипты нужно из корня проекта: scripts/step1_race.sh

URL="${URL:-http://127.0.0.1:8080}"
MARKET_PROJECT="${MARKET_PROJECT:-market}"
JSON='Content-Type: application/json'

PROBLEMS=()
VERDICT_DONE=0

psql_market() { docker exec -i "${MARKET_PROJECT}-postgres-1" psql -U market -d market -X -q "$@"; }
redis_cli()   { docker exec -i "${MARKET_PROJECT}-redis-1" redis-cli "$@"; }
mongo_sh()    { docker exec -i "${MARKET_PROJECT}-mongo-1" mongosh --quiet market "$@"; }

say()  { printf '\n\033[1m%s\033[0m\n' "$*"; }
info() { printf '  %s\n' "$*"; }

# problem "текст" — запомнить, что пошло не так; вердикт печатает finish.
problem() { PROBLEMS+=("$*"); info "- не так: $*"; }

# finish "что получилось" "подсказка" — печатает ровно одну строку-вердикт и завершает скрипт.
finish() {
  local ok_msg="$1" hint="$2" joined="" item
  VERDICT_DONE=1
  if [ "${#PROBLEMS[@]}" -eq 0 ]; then
    printf '\n\033[32m✓ %s\033[0m\n' "$ok_msg"
    exit 0
  fi
  for item in "${PROBLEMS[@]}"; do joined="${joined:+$joined; }$item"; done
  printf '\n\033[31m✗ %s (%s)\033[0m\n' "$joined" "$hint"
  exit 1
}

# Если скрипт упал сам (не по вердикту) — всё равно вывести строку ✗ и выполнить cleanup, если он объявлен.
on_exit() {
  local code=$?
  trap - EXIT
  if declare -F cleanup >/dev/null; then cleanup || true; fi
  if [ "$VERDICT_DONE" -eq 0 ]; then
    printf '\n\033[31m✗ скрипт прервался (код %s) (подсказка: смотри сообщения выше и лог make run)\033[0m\n' "$code"
    exit 1
  fi
  exit "$code"
}
trap on_exit EXIT

die() {
  VERDICT_DONE=1
  printf '\n\033[31m✗ %s (подсказка: %s)\033[0m\n' "$1" "$2"
  exit 1
}

# Сервис и контейнеры должны быть запущены: make deps && make run.
require_service() {
  if ! curl -fs -m 3 "$URL/healthz" >/dev/null 2>&1; then
    die "сервис не отвечает на $URL/healthz" "в корне проекта выполни make deps, потом make run в другом терминале"
  fi
  if ! psql_market -At -c 'select 1' >/dev/null 2>&1; then
    die "нет доступа к PostgreSQL в контейнере ${MARKET_PROJECT}-postgres-1" "выполни make deps"
  fi
}

# json_get 'выражение над d' — достать значение из JSON на stdin: json_get 'd["id"]'
json_get() { python3 -c "import sys,json;d=json.load(sys.stdin);print($1)"; }

# category_id — id категории для проверок (создаёт её, если нет).
category_id() {
  local id
  id="$(psql_market -At -c "select id from categories where name = 'Проверка скриптов' limit 1")"
  if [ -z "$id" ]; then
    curl -s -m 30 -o /dev/null -X POST "$URL/categories" -H "$JSON" -d '{"name":"Проверка скриптов"}' || true
    id="$(psql_market -At -c "select id from categories where name = 'Проверка скриптов' limit 1")"
  fi
  [ -n "$id" ] || die "не удалось создать категорию" "проверь POST /categories"
  printf '%s' "$id"
}

# new_product "имя" — создаёт категорию (если нет) и товар, печатает id товара.
new_product() {
  local name="$1" body
  body="$(curl -s -m 30 -X POST "$URL/products" -H "$JSON" \
    -d "{\"category_id\":$(category_id),\"name\":\"$name\",\"price\":100000}")"
  printf '%s' "$body" | json_get 'd["id"]' 2>/dev/null || die "не удалось создать товар: $body" "проверь POST /products"
}

# http_code МЕТОД ПУТЬ [тело] — печатает только код ответа.
http_code() {
  local method="$1" path="$2" body="${3:-}"
  if [ -n "$body" ]; then
    curl -s -m 30 -o /dev/null -w '%{http_code}' -X "$method" "$URL$path" -H "$JSON" -d "$body"
  else
    curl -s -m 30 -o /dev/null -w '%{http_code}' -X "$method" "$URL$path"
  fi
}

# stock_db ID — остаток прямо из базы (минуя сервис и кэш).
stock_db() { psql_market -At -c "select stock from products where id = $1"; }
