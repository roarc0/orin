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
FROM golang:1.24-alpine AS backend-builder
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
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend-builder /bin/orin /orin
EXPOSE 8080
ENTRYPOINT ["/orin"]
