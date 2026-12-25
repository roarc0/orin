set dotenv-load

# Default: list recipes
default:
    @just --list

# Start all services (db + backend + frontend); Ctrl-C stops everything
# Busy ports are skipped to the next free one; preferred ports: just dev 8090 5180
dev api_port=env("PORT", "8080") ui_port="5173":
    #!/usr/bin/env bash
    set -euo pipefail
    free_port() {
        local p=$1
        while lsof -nP -iTCP:$p -sTCP:LISTEN >/dev/null 2>&1; do p=$((p + 1)); done
        echo $p
    }
    # Vite allows one dev server per project; stop any other one holding the lock
    for pid in $(pgrep -f "node_modules/.bin/vite" || true); do
        if [ "$(lsof -a -p $pid -d cwd -Fn 2>/dev/null | sed -n 's/^n//p')" = "$PWD/frontend" ]; then
            echo "Stopping other Vite dev server for this project (PID $pid)"
            kill $pid 2>/dev/null || true
            for _ in 1 2 3 4 5; do kill -0 $pid 2>/dev/null || break; sleep 1; done
            kill -9 $pid 2>/dev/null || true
        fi
    done
    pkill -f "$PWD/backend/tmp/main" 2>/dev/null || true
    API_PORT=$(free_port {{api_port}})
    UI_PORT=$(free_port {{ui_port}})
    export PORT=$API_PORT VITE_API_URL=http://localhost:$API_PORT
    if [[ "${AUTH_MODE:-}" == google ]]; then
        export ORIN_PUBLIC_URL="${ORIN_PUBLIC_URL:-http://localhost:$UI_PORT}"
        export ORIN_API_TARGET="$VITE_API_URL" VITE_API_URL=""
        if [[ "$ORIN_PUBLIC_URL" != "http://localhost:$UI_PORT" ]]; then
            echo "Google sign-in uses $ORIN_PUBLIC_URL. Check the UI port and registered callback."
        fi
    fi
    docker compose up -d --wait db backups
    cleanup() {
        trap '' INT TERM EXIT
        echo; echo "Stopping dev services..."
        # INT lets air stop the backend binary it runs in its own process group
        kill -INT 0 2>/dev/null || true
        wait 2>/dev/null || true
        pkill -f "$PWD/backend/tmp/main" 2>/dev/null || true
        docker compose stop backups db >/dev/null
    }
    trap cleanup INT TERM EXIT
    (cd backend && go run github.com/air-verse/air@latest 2>&1 | sed 's/^/[backend]  /') &
    BACKEND=$!
    (unset GOOGLE_CLIENT_SECRET GOOGLE_CLIENT_ID ORIN_AI_KEY ORIN_AI_PASSWORD ORIN_SERPER_API_KEY DATABASE_URL; cd frontend && npm run dev -- --port $UI_PORT --strictPort 2>&1 | sed 's/^/[frontend] /') &
    FRONTEND=$!
    echo ""
    echo "  UI:      http://localhost:$UI_PORT"
    echo "  API:     http://localhost:$API_PORT"
    echo "  Metrics: http://localhost:$API_PORT/metrics"
    echo "  Ctrl-C to stop all"
    echo ""
    # Stop everything as soon as either service exits
    while kill -0 $BACKEND 2>/dev/null && kill -0 $FRONTEND 2>/dev/null; do sleep 1; done
    echo "A service exited; stopping all"
    exit 1

# Run backend only
backend:
    cd backend && go run github.com/air-verse/air@latest

# Run frontend dev server
frontend:
    cd frontend && npm run dev

# Regenerate proto → Go + TS
# Output paths in buf.gen.yaml are relative to api/proto
proto:
    cd api/proto && buf generate --template buf.gen.yaml

# Run database migrations up
migrate-up:
    cd backend && go run ./cmd/migrate up

# Run database migrations down (one step)
migrate-down:
    cd backend && go run ./cmd/migrate down

# Run fixed study exercises on the local Gemma endpoint with isolated PostgreSQL
evaluate:
    sh scripts/verify.sh evaluate

# Check both applications with disposable PostgreSQL
verify:
    sh scripts/verify.sh

# Run all backend tests
test:
    cd backend && go test ./...

# Lint backend
lint:
    cd backend && go vet ./...
    cd frontend && npm run check

# Build container image
image registry="ghcr.io/roarc" app="orin" version="dev":
    docker build \
        --build-arg VERSION={{version}} \
        -t {{registry}}/{{app}}:{{version}} \
        .

# Push container image
push-image registry="ghcr.io/roarc" app="orin" version="dev":
    docker push {{registry}}/{{app}}:{{version}}

# Generate sqlc Go code from queries
sqlc:
    cd backend && sqlc generate

# Tidy Go modules
tidy:
    cd backend && go mod tidy

# Update backend Go dependencies to latest
update-backend:
    cd backend && go get -u ./... && go mod tidy

# Update frontend npm dependencies to latest
update-frontend:
    cd frontend && npm update && npm install

# Transfer the development library to an empty Google account after a backup
claim-google account_id:
    cd backend && go run ./cmd/claim-google {{quote(account_id)}}
