#!/usr/bin/env bash
# Шаг 7. Отзывы лежат в MongoDB. Сервис должен быть запущен с REVIEWS_STORAGE=mongodb.
set -euo pipefail
source "$(dirname "$0")/lib.sh"
require_service

say "Шаг 7. Отзывы в MongoDB"
info "Сервис должен работать с REVIEWS_STORAGE=mongodb. make run читает deploy/.env и перекрывает"
info "переменную из командной строки, поэтому впиши REVIEWS_STORAGE=mongodb в deploy/.env и перезапусти make run."

id="$(new_product "Отзывы $(date +%s)")"
info "товар $id"

ids=()
for n in 1 2 3; do
  body="$(curl -s -m 30 -w '\n%{http_code}' -X POST "$URL/products/$id/reviews" -H "$JSON" \
    -d "{\"author\":\"Автор $n\",\"rating\":$((n + 2)),\"comment\":\"Отзыв номер $n\"}")"
  code="${body##*$'\n'}"
  [ "$code" = 201 ] || die "POST отзыва $n дал $code вместо 201: $(printf '%s' "${body%$'\n'*}" | tr -d '\n')" "реализуй Create в internal/storage/mongodb/reviews (InsertOne)"
  ids+=("$(printf '%s' "${body%$'\n'*}" | json_get 'd["id"]')")
  sleep 0.1
done
info "создано три отзыва: ${ids[*]}"

in_pg="$(psql_market -At -c "select count(*) from reviews where product_id = $id")"
in_mongo="$(mongo_sh --eval "db.reviews.countDocuments({product_id: $id})")"
info "в PostgreSQL отзывов товара: $in_pg, в MongoDB: $in_mongo"
if [ "$in_pg" != 0 ]; then
  die "отзывы попали в PostgreSQL, а не в MongoDB" "сервис запущен с REVIEWS_STORAGE=postgres: впиши REVIEWS_STORAGE=mongodb в deploy/.env и перезапусти make run"
fi
[ "$in_mongo" = 3 ] || problem "в коллекции reviews MongoDB $in_mongo документов вместо 3"
info "db.reviews.find() в mongosh:"
mongo_sh --eval "db.reviews.find({product_id: $id}, {comment: 1, created_at: 1}).sort({created_at: -1}).forEach(printjson)" | sed 's/^/    /'

page1="$(curl -s -m 30 "$URL/products/$id/reviews?page=1&size=2")"
page2="$(curl -s -m 30 "$URL/products/$id/reviews?page=2&size=2")"
got1="$(printf '%s' "$page1" | json_get '",".join(r["id"] for r in d["reviews"])' 2>/dev/null || true)"
total="$(printf '%s' "$page1" | json_get 'd["total"]' 2>/dev/null || echo ?)"
got2="$(printf '%s' "$page2" | json_get '",".join(r["id"] for r in d["reviews"])' 2>/dev/null || true)"
info "страница 1 (size=2): $got1, total=$total; страница 2: $got2"
[ "$got1" = "${ids[2]},${ids[1]}" ] || problem "страница 1 — не два самых новых отзыва по убыванию created_at"
[ "$total" = 3 ] || problem "total=$total вместо 3"
[ "$got2" = "${ids[0]}" ] || problem "страница 2 — не один самый старый отзыв"

d1="$(http_code DELETE "/reviews/${ids[2]}")"
d2="$(http_code DELETE "/reviews/${ids[2]}")"
total="$(curl -s -m 30 "$URL/products/$id/reviews" | json_get 'd["total"]' 2>/dev/null || echo ?)"
info "DELETE отзыва: $d1, повторный DELETE: $d2, total после удаления: $total"
[ "$d1" = 204 ] || problem "первый DELETE дал $d1 вместо 204"
[ "$d2" = 404 ] || problem "повторный DELETE дал $d2 вместо 404"
[ "$total" = 2 ] || problem "после удаления total=$total вместо 2"

finish "отзывы пишутся в MongoDB, список по страницам и удаление работают" \
  "Create — InsertOne; ByProduct — CountDocuments + Find (сорт created_at и _id по убыванию, skip/limit); Delete — DeleteOne, при DeletedCount == 0 верни mongo.ErrNoDocuments"
