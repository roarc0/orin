# Stage 1: Build frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app
COPY api/ts/ ./api/ts/
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build backend (embeds frontend)
FROM golang:1.26-alpine AS backend-builder
WORKDIR /app
COPY api/go/ ./api/go/
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# Replace the placeholder with the real built frontend assets
COPY --from=frontend-builder /app/frontend/build ./internal/frontend/build/
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/orin ./cmd/server

# Stage 3: Runtime
FROM scratch
COPY --from=backend-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=backend-builder /etc/passwd /etc/passwd
COPY --from=backend-builder /app/backend/migrations /migrations
COPY --from=backend-builder /bin/orin /orin
USER nobody
EXPOSE 8080
ENTRYPOINT ["/orin"]
