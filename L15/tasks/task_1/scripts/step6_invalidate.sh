#!/usr/bin/env bash
# Шаг 6. Любое изменение товара сбрасывает его карточку в Redis.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
require_service

say "Шаг 6. Сброс карточки: кладём в Redis «устаревший» ключ и смотрим, исчезает ли он после изменения"

seed() { for pid in "$@"; do redis_cli SET "product:v1:$pid" stale EX 300 >/dev/null; done; }
check() {
  local what="$1" left="" pid
  shift
  for pid in "$@"; do
    [ "$(redis_cli EXISTS "product:v1:$pid")" = 1 ] && left="$left $pid"
  done
  if [ -n "$left" ]; then
    problem "после $what ключ остался у товара(ов):$left"
  else
    info "после $what ключ удалён"
  fi
}

a="$(new_product "Сброс A $(date +%s)")"
b="$(new_product "Сброс B $(date +%s)")"
http_code PATCH "/products/$a/stock" '{"delta":10,"type":"receipt"}' >/dev/null
http_code PATCH "/products/$b/stock" '{"delta":10,"type":"receipt"}' >/dev/null

seed "$a"
code="$(http_code PATCH "/products/$a/stock" '{"delta":1,"type":"receipt"}')"
[ "$code" = 200 ] || problem "PATCH /products/$a/stock дал $code вместо 200"
check "PATCH /products/$a/stock" "$a"

seed "$a"
code="$(http_code PUT "/products/$a" "{\"category_id\":$(category_id),\"name\":\"Новое имя\",\"price\":120000}")"
[ "$code" = 200 ] || problem "PUT /products/$a дал $code вместо 200"
check "PUT /products/$a" "$a"

seed "$a" "$b"
code="$(http_code POST /stock-changes \
  "{\"type\":\"receipt\",\"lines\":[{\"product_id\":$a,\"delta\":1},{\"product_id\":$b,\"delta\":1}]}")"
[ "$code" = 200 ] || problem "POST /stock-changes дал $code вместо 200"
check "POST /stock-changes" "$a" "$b"

seed "$a"
code="$(http_code DELETE "/products/$a")"
[ "$code" = 204 ] || problem "DELETE /products/$a дал $code вместо 204"
check "DELETE /products/$a" "$a"
redis_cli DEL "product:v1:$b" >/dev/null

finish "PATCH, PUT и накладная ответили 200, DELETE — 204, ключ карточки удалён" \
  "в обёртках Update, Delete, UpdateStock, UpdateStockBatch после успешного next.* удали ключ product:v1:<id> (DEL), для накладной — ключи всех товаров"
