#!/usr/bin/env bash
# Шаг 4. Отчёт читает products и stock_audit на одном снимке данных.
# Две сессии psql: A блокирует stock_audit, отчёт встаёт на втором запросе, A меняет данные и коммитит.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
require_service

work="$(mktemp -d)"
flag="$work/release"
cleanup() {
  touch "$flag" 2>/dev/null || true
  [ -n "${session_pid:-}" ] && { kill "$session_pid" 2>/dev/null || true; wait "$session_pid" 2>/dev/null || true; }
  [ -n "${curl_pid:-}" ] && { kill "$curl_pid" 2>/dev/null || true; wait "$curl_pid" 2>/dev/null || true; }
  rm -rf "$work"
}

say "Шаг 4. Отчёт на снимке данных: сессия A держит блокировку stock_audit, пока идёт запрос отчёта"
id="$(new_product "Снимок $(date +%s)")"
http_code PATCH "/products/$id/stock" '{"delta":5,"type":"receipt"}' >/dev/null
info "товар $id, приход 5"
# Следы прошлых неудачных запусков (например, шага 1 или 2) могли оставить в базе расхождение units и audit_units.
baseline="$(psql_market -At -c "select (select coalesce(sum(stock), 0) from products) - (select coalesce(sum(delta), 0) from stock_audit)")"
[ "$baseline" = 0 ] || info "в базе уже есть расхождение $baseline между остатками и журналом (след прошлых запусков); сравниваем с ним"

# Сессия A: begin; lock table; ждём флаг; update + insert; commit.
(
  echo "begin;"
  echo "lock table stock_audit in access exclusive mode;"
  while [ ! -e "$flag" ]; do sleep 0.1; done
  echo "update products set stock = stock + 3 where id = $id;"
  echo "insert into stock_audit (product_id, type, delta, stock_after) values ($id, 'receipt', 3, 8);"
  echo "commit;"
) | psql_market -v ON_ERROR_STOP=1 >"$work/session_a.log" 2>&1 &
session_pid=$!

for _ in $(seq 100); do
  held="$(psql_market -At -c "select count(*) from pg_locks where relation = 'stock_audit'::regclass and mode = 'AccessExclusiveLock' and granted")"
  [ "$held" -ge 1 ] && break
  sleep 0.1
done
[ "${held:-0}" -ge 1 ] || die "сессия A не получила блокировку stock_audit" "посмотри $work/session_a.log; возможно, таблицу держит другая сессия"
info "сессия A: begin; lock table stock_audit in access exclusive mode — блокировка взята"

curl -s -m 60 -o "$work/report.json" -w '%{http_code}' "$URL/reports/stock" >"$work/code" &
curl_pid=$!

waiting=0
for _ in $(seq 100); do
  waiting="$(psql_market -At -c "select count(*) from pg_stat_activity where pid <> pg_backend_pid() and wait_event_type = 'Lock' and query ilike '%stock_audit%'")"
  [ "$waiting" -ge 1 ] && break
  sleep 0.1
done
if [ "$waiting" -lt 1 ]; then
  die "запрос отчёта не встал в ожидание на stock_audit за 10 секунд" "порядок запросов в reports/stock.go менять нельзя: сначала products, потом stock_audit; сервис должен быть запущен"
fi
info "отчёт прочитал products и ждёт блокировку stock_audit"

touch "$flag"
info "сессия A: update products set stock = stock + 3, insert в stock_audit, commit"
wait "$session_pid" || problem "сессия A завершилась с ошибкой: $(tr '\n' ' ' <"$work/session_a.log")"
session_pid=""
wait "$curl_pid" || true
curl_pid=""

code="$(cat "$work/code")"
body="$(cat "$work/report.json")"
info "ответ отчёта: $code $body"
if [ "$code" != 200 ]; then
  problem "отчёт ответил $code"
else
  consistent="$(printf '%s' "$body" | json_get 'd["consistent"]')"
  units="$(printf '%s' "$body" | json_get 'd["units"]')"
  audit_units="$(printf '%s' "$body" | json_get 'd["audit_units"]')"
  if [ $((units - audit_units)) -ne "$baseline" ]; then
    problem "units=$units, audit_units=$audit_units: два запроса увидели данные на разные моменты (consistent=$consistent)"
  fi
fi

finish "отчёт согласован: оба запроса видели одни и те же данные" \
  "выполни оба запроса в одной транзакции: pgx.BeginTxFunc с IsoLevel RepeatableRead и AccessMode ReadOnly"
