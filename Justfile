set dotenv-load

# Default: list recipes
default:
    @just --list

# Start all services (db + backend + frontend); Ctrl-C stops everything
# Override ports if busy: just dev 8081 5174
dev api_port=env("PORT", "8080") ui_port="5173":
    #!/usr/bin/env bash
    set -euo pipefail
    for p in {{api_port}} {{ui_port}}; do
        if lsof -nP -iTCP:$p -sTCP:LISTEN >/dev/null 2>&1; then
            echo "Port $p already in use:"; lsof -nP -iTCP:$p -sTCP:LISTEN
            echo "Pick other ports, e.g.: just dev 8081 5174"; exit 1
        fi
    done
    export PORT={{api_port}} VITE_API_URL=http://localhost:{{api_port}}
    docker compose up -d --wait db
    cleanup() {
        trap '' INT TERM EXIT
        echo; echo "Stopping dev services..."
        # INT lets air stop the backend binary it runs in its own process group
        kill -INT 0 2>/dev/null || true
        wait 2>/dev/null || true
        pkill -f "$PWD/backend/tmp/main" 2>/dev/null || true
        docker compose stop db >/dev/null
    }
    trap cleanup INT TERM EXIT
    (cd backend && go run github.com/air-verse/air@latest 2>&1 | sed 's/^/[backend]  /') &
    (cd frontend && npm run dev -- --port {{ui_port}} --strictPort 2>&1 | sed 's/^/[frontend] /') &
    echo ""
    echo "  UI:      http://localhost:{{ui_port}}"
    echo "  API:     http://localhost:{{api_port}}"
    echo "  Metrics: http://localhost:{{api_port}}/metrics"
    echo "  Ctrl-C to stop all"
    echo ""
    wait

# Run backend only
backend:
    cd backend && go run github.com/air-verse/air@latest

# Run frontend dev server
frontend:
    cd frontend && npm run dev

# Regenerate proto → Go + TS
proto:
    buf generate --config api/proto/buf.yaml --template api/proto/buf.gen.yaml

# Run database migrations up
migrate-up:
    cd backend && go run ./cmd/migrate up

# Run database migrations down (one step)
migrate-down:
    cd backend && go run ./cmd/migrate down

# Run all backend tests
test:
    cd backend && go test ./...

# Lint backend
lint:
    cd backend && go vet ./...
    cd frontend && npm run lint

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
