#!/bin/sh
# Always isolate integration tests from the configured library.
set -eu
cd "$(dirname "$0")/.."
export POSTGRES_PASSWORD="$(openssl rand -hex 18)"
test -n "$POSTGRES_PASSWORD"
cid=$(docker run --rm -d -e POSTGRES_PASSWORD -p 127.0.0.1::5432 postgres:16-alpine)
trap 'docker stop -t 2 "$cid" >/dev/null' EXIT
trap 'exit 1' INT TERM
addr=$(docker port "$cid" 5432/tcp)
case "$addr" in 127.0.0.1:*) ;; *) exit 1 ;; esac
export DATABASE_URL="postgres://postgres:$POSTGRES_PASSWORD@$addr/postgres?sslmode=disable"
unset MIGRATIONS_DIR POSTGRES_PASSWORD
attempt=0
until docker exec "$cid" pg_isready -h 127.0.0.1 -U postgres >/dev/null; do
    attempt=$((attempt+1))
    [ "$attempt" -lt 60 ] || exit 1
    sleep 1
done
(
    cd backend
    go run ./cmd/migrate
    if [ "${1:-}" = evaluate ]; then
        ORIN_EVAL=1 go test -timeout 15m -count=1 -v ./internal/agent -run '^TestLiveGemma$'
        exit
    fi
    go test -count=1 ./...
    go vet ./...
)
(
    [ "${1:-}" != evaluate ] || exit 0
    cd frontend
    npm run check
    node --experimental-strip-types --test tests/*.test.mjs
    npm run build
)
