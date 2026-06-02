set dotenv-load

# Default: list recipes
default:
    @just --list

# Start all services (db + backend + frontend)
# Tip: install mprocs (brew install mprocs) for a better multi-process dev experience
dev:
    docker compose up -d db
    @echo "Start backend in one terminal: just backend"
    @echo "Start frontend in another terminal: just frontend"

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
