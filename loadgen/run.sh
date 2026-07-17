#!/bin/sh

BASE="http://app:3000/api"
API_KEY="api_key"
DELAY="${DELAY:-2}"

log() { echo "[loadgen] $(date '+%H:%M:%S') $1"; }

# wait for app to be ready
log "waiting for app..."
until wget -qO- "$BASE/users" >/dev/null 2>&1; do sleep 2; done
log "app is ready, starting load"

# register users
for i in 1 2 3; do
  curl -s -X POST "$BASE/users/register" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"user${i}\",\"email\":\"user${i}@demo.com\",\"password\":\"password123\"}" > /dev/null
done
log "registered 3 users"

# create some products (authenticated)
for i in 1 2 3; do
  curl -s -X POST "$BASE/products" \
    -H "Content-Type: application/json" \
    -H "X-API-Key: $API_KEY" \
    -H "X-User-ID: $i" \
    -d "{\"name\":\"Product ${i}\",\"description\":\"Demo product ${i}\",\"price\":${i}0000,\"stock\":$((i * 10))}" > /dev/null
done
log "created 3 products"

# create some reviews
for i in 1 2 3; do
  curl -s -X POST "$BASE/reviews" \
    -H "Content-Type: application/json" \
    -H "X-API-Key: $API_KEY" \
    -H "X-User-ID: $((( i % 3 ) + 1))" \
    -d "{\"product_id\":${i},\"rating\":$((i + 2)),\"comment\":\"Review for product ${i}\"}" > /dev/null
done
log "created 3 reviews"

COUNTER=0
while true; do
  COUNTER=$((COUNTER + 1))

  # --- PUBLIC ENDPOINTS (no auth) ---
  curl -s "$BASE/users" > /dev/null
  log "#${COUNTER} GET /users (public)"

  curl -s "$BASE/products" > /dev/null
  log "#${COUNTER} GET /products (public)"

  curl -s "$BASE/products/1" > /dev/null
  log "#${COUNTER} GET /products/1 (public)"

  curl -s "$BASE/products/1/reviews" > /dev/null
  log "#${COUNTER} GET /products/1/reviews (public)"

  curl -s "$BASE/reviews/1" > /dev/null
  log "#${COUNTER} GET /reviews/1 (public)"

  # --- AUTHENTICATED REQUESTS ---
  # update product
  curl -s -X PUT "$BASE/products/1" \
    -H "Content-Type: application/json" \
    -H "X-API-Key: $API_KEY" \
    -H "X-User-ID: 1" \
    -d "{\"name\":\"Updated Product\",\"description\":\"Updated at round ${COUNTER}\",\"price\":99000,\"stock\":50}" > /dev/null
  log "#${COUNTER} PUT /products/1 (auth)"

  # create review
  curl -s -X POST "$BASE/reviews" \
    -H "Content-Type: application/json" \
    -H "X-API-Key: $API_KEY" \
    -H "X-User-ID: 2" \
    -d "{\"product_id\":2,\"rating\":$(( (COUNTER % 5) + 1 )),\"comment\":\"Round ${COUNTER} review\"}" > /dev/null
  log "#${COUNTER} POST /reviews (auth)"

  # --- INTENTIONAL ERRORS ---

  # 401 - no api key
  curl -s -X POST "$BASE/products" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"Unauthorized\"}" > /dev/null
  log "#${COUNTER} POST /products (NO AUTH - expect 401)"

  # 401 - wrong api key
  curl -s -X DELETE "$BASE/products/1" \
    -H "X-API-Key: wrong_key" \
    -H "X-User-ID: 1" > /dev/null
  log "#${COUNTER} DELETE /products/1 (WRONG KEY - expect 401)"

  # 404 - product not found
  curl -s "$BASE/products/99999" > /dev/null
  log "#${COUNTER} GET /products/99999 (expect 404)"

  # 400 - bad request body
  curl -s -X POST "$BASE/users/register" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"\",\"email\":\"not-an-email\"}" > /dev/null
  log "#${COUNTER} POST /users/register (BAD DATA - expect 400)"

  # 409 - duplicate email
  curl -s -X POST "$BASE/users/register" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"dup\",\"email\":\"user1@demo.com\",\"password\":\"password123\"}" > /dev/null
  log "#${COUNTER} POST /users/register (DUPLICATE - expect 409)"

  sleep "$DELAY"
done
