#!/usr/bin/env bash
# Шаг 1. 50 одновременных списаний по 1 штуке при остатке 10: должно пройти ровно 10.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
require_service

say "Шаг 1. Остаток считает база: 2 раунда, в каждом 50 одновременных списаний по 1 штуке при остатке 10"

for round in 1 2; do
  id="$(new_product "Гонка $round $(date +%s)")"
  http_code PATCH "/products/$id/stock" '{"delta":10,"type":"receipt"}' >/dev/null
  codes="$(seq 50 | xargs -P 50 -I{} curl -s -m 30 -o /dev/null -w '%{http_code}\n' \
    -X PATCH "$URL/products/$id/stock" -H "$JSON" -d '{"delta":-1,"type":"write_off"}' | sort)"
  ok="$(grep -c '^200$' <<<"$codes" || true)"
  conflict="$(grep -c '^409$' <<<"$codes" || true)"
  stock="$(stock_db "$id")"
  audit="$(psql_market -At -c "select count(*) from stock_audit where product_id = $id and type = 'write_off'")"
  info "раунд $round, товар $id: ответов 200 — $ok, 409 — $conflict, остаток в базе — $stock, записей write_off в журнале — $audit"

  if [ "$ok" != 10 ] || [ "$conflict" != 40 ] || [ "$stock" != 0 ] || [ "$audit" != 10 ]; then
    problem "раунд $round: 200 — $ok (нужно 10), 409 — $conflict (нужно 40), остаток $stock (нужен 0), в журнале $audit (нужно 10)"
  fi
done

finish "ровно 10 списаний прошли, остальные получили 409, остаток 0, журнал сходится" \
  "считай новый остаток в самом SQL: update … set stock = stock + \$2 … returning stock, а не select в Go и set stock = значение"
