#!/usr/bin/env bash
# Шаг 5. Карточка товара читается из Redis.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
require_service

say "Шаг 5. Карточка из Redis: промах, ключ и TTL, попадание, изменение в обход сервиса"
id="$(new_product "Кэш $(date +%s)")"
key="product:v1:$id"
redis_cli DEL "$key" >/dev/null

old_name="$(curl -s -m 30 "$URL/products/$id" | json_get 'd["name"]')"
exists="$(redis_cli EXISTS "$key")"
ttl="$(redis_cli TTL "$key")"
info "первый GET (промах): имя «$old_name», ключ $key есть: $exists, TTL: $ttl"
[ "$exists" = 1 ] || problem "после GET ключа $key нет в Redis"
[ "$ttl" -gt 0 ] || problem "у ключа нет срока жизни (TTL $ttl)"

psql_market -c "update products set name = 'Изменено в обход сервиса' where id = $id" >/dev/null
name="$(curl -s -m 30 "$URL/products/$id" | json_get 'd["name"]')"
info "имя изменено прямым SQL, второй GET (попадание): «$name»"
[ "$name" = "$old_name" ] || problem "GET отдал «$name», а ждали старое имя из кэша"

redis_cli DEL "$key" >/dev/null
name="$(curl -s -m 30 "$URL/products/$id" | json_get 'd["name"]')"
exists="$(redis_cli EXISTS "$key")"
info "ключ удалён вручную, третий GET: «$name», ключ снова есть: $exists"
[ "$name" = "Изменено в обход сервиса" ] || problem "после DEL ключа GET отдал «$name», а ждали новое имя из PostgreSQL"
[ "$exists" = 1 ] || problem "после промаха ключ не появился снова"

finish "карточка кладётся в Redis с TTL, читается из кэша и после DEL снова из PostgreSQL" \
  "в ByID обёртки: GET из Redis → на redis.Nil идти в next.ByID → SET с r.ttl; ошибки Redis — WARN и чтение из next"
