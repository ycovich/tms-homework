#!/usr/bin/env bash
# Шаг 3. 100 накладных с двумя одинаковыми товарами в разном порядке: все ответы 200.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
require_service

requests=100
say "Шаг 3. Накладная без deadlock: 3 раунда, в каждом $requests одновременных накладных (половина A,B — половина B,A)"

for round in 1 2 3; do
  a="$(new_product "Накладная A$round $(date +%s)")"
  b="$(new_product "Накладная B$round $(date +%s)")"
  http_code POST /stock-changes \
    "{\"type\":\"receipt\",\"lines\":[{\"product_id\":$a,\"delta\":1000},{\"product_id\":$b,\"delta\":1000}]}" >/dev/null
  forward="{\"type\":\"write_off\",\"lines\":[{\"product_id\":$a,\"delta\":-1},{\"product_id\":$b,\"delta\":-1}]}"
  reverse="{\"type\":\"write_off\",\"lines\":[{\"product_id\":$b,\"delta\":-1},{\"product_id\":$a,\"delta\":-1}]}"
  out="$(mktemp)"
  pids=()
  for i in $(seq "$requests"); do
    if [ $((i % 2)) -eq 0 ]; then body="$forward"; else body="$reverse"; fi
    curl -s -m 60 -o /dev/null -w '%{http_code}\n' -X POST "$URL/stock-changes" -H "$JSON" -d "$body" >>"$out" &
    pids+=($!)
  done
  wait "${pids[@]}"
  summary="$(sort "$out" | uniq -c | tr -s ' ' | tr '\n' ';')"
  ok="$(grep -c '^200$' "$out" || true)"
  rm -f "$out"
  info "раунд $round, товары $a и $b: коды ответов — $summary"
  if [ "$ok" != "$requests" ]; then
    problem "раунд $round: ответов 200 — $ok из $requests (нужны все 200). 500 — взаимная блокировка, 503 — запрос не дождался блокировки"
  fi
done

finish "в каждом раунде все 100 накладных ответили 200" \
  "перед транзакцией отсортируй строки накладной по ProductID (sortForLocking), чтобы все блокировали товары в одном порядке. 500 — deadlock, 503 — запрос не дождался блокировки"
