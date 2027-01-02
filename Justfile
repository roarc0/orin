set dotenv-load

# Default: list recipes
default:
    @just --list

alias run := dev

# First run creates .env and installs frontend packages.
# Busy ports are skipped to the next free one; preferred ports: just run 8090 5180
# The UI port defaults to the one in ORIN_PUBLIC_URL with Google sign-in, else 5173.
# Start everything (db + backend + frontend); Ctrl-C stops it all
dev api_port=env("PORT", "8080") ui_port="":
    #!/usr/bin/env bash
    set -euo pipefail
    if [ ! -f .env ]; then
        echo "Creating .env from .env.example"
        cp .env.example .env
        # Restart so just loads the new file
        exec {{quote(just_executable())}} dev {{quote(api_port)}} {{quote(ui_port)}}
    fi
    for tool in docker go npm; do
        command -v $tool >/dev/null || { echo "Missing $tool. See Requirements in README.md"; exit 1; }
    done
    if ! docker info >/dev/null 2>&1; then
        if [ "$(uname)" = Darwin ]; then
            echo "Starting Docker..."
            open -ga Docker || true
            for _ in $(seq 60); do docker info >/dev/null 2>&1 && break; sleep 2; done
        fi
        docker info >/dev/null 2>&1 || { echo "Docker is not running. Start it and retry"; exit 1; }
    fi
    if [ ! -f frontend/node_modules/.package-lock.json ] || [ frontend/package-lock.json -nt frontend/node_modules/.package-lock.json ]; then
        echo "Installing frontend packages..."
        (cd frontend && npm ci --no-audit --no-fund)
    fi
    WANT_UI_PORT={{quote(ui_port)}}
    if [[ -z "$WANT_UI_PORT" && "${AUTH_MODE:-}" == google && "${ORIN_PUBLIC_URL:-}" =~ ^http://localhost:([0-9]+)$ ]]; then
        WANT_UI_PORT=${BASH_REMATCH[1]}
    fi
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
    UI_PORT=$(free_port "${WANT_UI_PORT:-5173}")
    export PORT=$API_PORT VITE_API_URL=http://localhost:$API_PORT
    if [[ "${AUTH_MODE:-}" == google ]]; then
        export ORIN_PUBLIC_URL="${ORIN_PUBLIC_URL:-http://localhost:$UI_PORT}"
        export ORIN_API_TARGET="$VITE_API_URL" VITE_API_URL=""
        if [[ "$ORIN_PUBLIC_URL" != "http://localhost:$UI_PORT" ]]; then
            echo "Google sign-in uses $ORIN_PUBLIC_URL. Check the UI port and registered callback."
        fi
    fi
    # Reuse the configured model server, or start one if nothing is listening.
    # Squirrel only accepts servers it launched, so let it start the shared one.
    export ORIN_AI_AUTOSTART="${ORIN_AI_AUTOSTART:-1}"
    AI_URL=http://127.0.0.1:7342/v1
    SQUIRREL=""
    if [[ "$ORIN_AI_AUTOSTART" == 1 && "${ORIN_AI_URL:-$AI_URL}" == "$AI_URL" && "${ORIN_AI_MODEL:-gemma-4-12b-it}" == gemma-4-12b-it \
        && -z "${ORIN_AI_MODEL_FILE:-}" && -f ../squirrel/data/models/gemma-4-12B-it-qat-UD-Q4_K_XL.gguf ]] \
        && grep -q '^ai-start' ../squirrel/justfile 2>/dev/null && ! curl -s -m 3 -o /dev/null "$AI_URL/models"; then
        SQUIRREL=1
        export ORIN_AI_AUTOSTART=0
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
    if [[ -n "$SQUIRREL" ]]; then
        # A clean environment keeps Orin's settings and secrets out of Squirrel
        (cd ../squirrel && env -i HOME="$HOME" PATH="$PATH" {{quote(just_executable())}} ai-start 2>&1 | sed 's/^/[model]    /') &
    fi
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
