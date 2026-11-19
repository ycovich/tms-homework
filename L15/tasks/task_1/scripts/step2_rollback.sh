#!/usr/bin/env bash
# Шаг 2. Если запись в журнал упала, остаток не должен измениться.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
require_service

cleanup() {
  psql_market -c 'drop trigger if exists step2_fail_trg on stock_audit' -c 'drop function if exists step2_fail()' >/dev/null 2>&1
}

say "Шаг 2. Остаток и журнал одной транзакцией: ломаем журнал триггером на delta = 777"
psql_market -v ON_ERROR_STOP=1 >/dev/null <<'SQL'
create or replace function step2_fail() returns trigger as $$
begin
  if new.delta = 777 then
    raise exception 'step2: журнал сломан специально';
  end if;
  return new;
end $$ language plpgsql;
drop trigger if exists step2_fail_trg on stock_audit;
create trigger step2_fail_trg before insert on stock_audit
  for each row execute function step2_fail();
SQL
info "триггер step2_fail_trg создан, после проверки он будет удалён"

id="$(new_product "Откат $(date +%s)")"
code="$(http_code PATCH "/products/$id/stock" '{"delta":777,"type":"receipt"}')"
stock="$(stock_db "$id")"
audit="$(psql_market -At -c "select count(*) from stock_audit where product_id = $id")"
info "приход 777 при сломанном журнале: ответ $code, остаток в базе $stock, записей в журнале $audit"

case "$code" in 5??) ;; *) problem "приход 777 дал $code вместо 5xx" ;; esac
[ "$stock" = 0 ] || problem "журнал не записан, а остаток стал $stock (должен остаться 0)"
[ "$audit" = 0 ] || problem "в журнале $audit записей, а должно быть 0"

code="$(http_code PATCH "/products/$id/stock" '{"delta":5,"type":"receipt"}')"
stock="$(stock_db "$id")"
after="$(psql_market -At -c "select coalesce(max(stock_after), -1) from stock_audit where product_id = $id")"
audit="$(psql_market -At -c "select count(*) from stock_audit where product_id = $id")"
info "обычный приход 5: ответ $code, остаток $stock, записей в журнале $audit, stock_after $after"
[ "$code" = 200 ] || problem "обычный приход 5 дал $code вместо 200"
[ "$stock" = 5 ] && [ "$audit" = 1 ] && [ "$after" = 5 ] || problem "после прихода 5 остаток $stock, записей $audit, stock_after $after (ожидалось 5, 1, 5)"

finish "при сбое журнала остаток откатился, обычный приход работает" \
  "оберни изменение остатка и запись в журнал в pgx.BeginFunc(ctx, r.pool, …) и вызывай changeStock с tx, а не с пулом"
