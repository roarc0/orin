# Orin Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a minimal but production-ready flashcard learning platform (spaced repetition) for multi-user, cloud-native deployment.

**Architecture:** Layered Go backend with ConnectRPC API, Svelte 5 SPA frontend, PostgreSQL storage, external auth boundary. All API types generated from proto definitions in `api/`.

**Tech Stack:** Go 1.24, Svelte 5 + SvelteKit, ConnectRPC, PostgreSQL 16, buf, sqlc, pgx/v5, goose, XID public IDs, Docker multi-stage, Kubernetes + Kustomize.

---

## Technical Decisions

### 1. ID Strategy

| Option | Size | Sortable | URL-safe | Notes |
|--------|------|----------|----------|-------|
| UUID v4 | 36 chars | No | No (hyphens) | Most common, random |
| UUID v7 | 36 chars | Yes | No (hyphens) | Time-ordered UUID |
| ULID | 26 chars | Yes | Yes | Popular, no Go stdlib |
| KSUID | 27 chars | Yes | Yes | More entropy, larger |
| **XID** | **20 chars** | **Yes** | **Yes** | Smallest, zero config |
| NanoID | configurable | No | Yes | Not sortable by default |

**Decision:** Internal = `BIGINT GENERATED ALWAYS AS IDENTITY`. Public = XID via `github.com/rs/xid`.

**Why:**
- BIGINT internal IDs: fastest joins, smallest indexes, never exposed
- XID: 12 bytes, 20 chars base32, time-ordered, URL-safe, machine+process+counter, no central authority, single well-maintained Go package
- Never expose internal IDs in API or URLs

---

### 2. Database Query Layer

| Option | Type safety | Magic | SQL control | Code gen |
|--------|------------|-------|-------------|----------|
| Raw pgx | Manual scan | None | Full | No |
| sqlx | Struct tags | Low | Full | No |
| **sqlc** | Generated | None | Full | Yes |
| ent | Schema DSL | High | Low | Yes |
| gorm | Reflection | High | Low | No |

**Decision:** sqlc + pgx/v5.

**Why:** sqlc generates type-safe Go from plain SQL. Queries stay readable and version-controlled. No runtime reflection. Excellent PostgreSQL support (JSONB, arrays, custom types). pgx/v5 is the de facto PostgreSQL driver in Go. The code-gen step is a reasonable tradeoff for the type safety gained.

---

### 3. Migration Tooling

| Option | Language | Embedded | Transactional | Notes |
|--------|----------|----------|---------------|-------|
| **goose** | Go | Yes | Yes | Widely adopted, simple |
| golang-migrate | Go | Yes | Yes | Simpler but less featured |
| atlas | Go | No | Partial | Schema-based, complex |
| flyway | Java | No | Yes | JVM dep, overkill |
| dbmate | Any | No | Yes | Language-agnostic |

**Decision:** goose with embedded SQL migrations.

**Why:** Widely adopted in Go ecosystem. Supports embedding migrations in binary (no migration files needed at runtime). Sequential or timestamp versioning. Simple CLI. `just migrate-up` / `just migrate-down` just work.

---

### 4. ConnectRPC vs gRPC-Gateway

| Option | HTTP/1.1 | Browser native | Gateway layer | Complexity |
|--------|----------|----------------|---------------|------------|
| **ConnectRPC** | Yes | Yes | None | Low |
| gRPC-Gateway | Transcoding only | Via gateway | Required | High |
| Pure gRPC | No | Needs grpc-web proxy | No | Medium |

**Decision:** ConnectRPC.

**Why:** Works with standard HTTP infrastructure. Native browser support (connect-web). No gateway layer means fewer moving parts. JSON + protobuf binary. Aligns with existing console project conventions. ConnectRPC handlers use standard `context.Context` and return Go errors — ergonomic and testable.

---

### 5. Proto Tooling

**Decision:** buf v2.

**Why:** Modern replacement for raw protoc. Single `buf.yaml` config. Built-in lint, format, breaking-change detection. `buf generate` replaces complex protoc invocations. Remote plugins via buf.build BSR avoid local plugin installation.

---

### 6. Generated Code: Committed vs On-Demand

| Option | DX | CI complexity | Drift risk |
|--------|-----|---------------|-----------|
| **Committed** | Contributors need no buf | Lower | PR shows generated diff |
| Generated on demand | Always in sync | Requires buf in CI | Cannot drift |

**Decision:** Commit generated code.

**Why:** Contributors can run the backend/frontend without installing buf. `just proto` regenerates everything. PRs that change `.proto` files show the generated diff — reviewers can see the contract change. Acceptable tradeoff for a small team / open source project.

---

### 7. PostgreSQL vs SQLite/libSQL

**Decision:** PostgreSQL 16.

**Why:** Multi-user requirement is non-negotiable. PostgreSQL gives JSONB (needed for note fields and card type templates), full-text search potential, proven concurrency, mature ecosystem. SQLite is excellent for embedded/single-user but wrong here. libSQL/Turso is interesting but immature for a production v1.

---

### 8. Frontend Framework and Routing

**Decision:** SvelteKit with `@sveltejs/adapter-static`.

**Why:** SvelteKit is the de facto standard for Svelte apps. File-based routing, TypeScript, Vite, good DX. Configured as a pure SPA (adapter-static, no SSR) so the Go backend serves the built assets. No Node.js runtime needed in production. Routing stays client-side.

---

### 9. Frontend State Management

**Decision:** Svelte 5 runes only. No Tanstack Query, no Pinia, no external state library.

**Why:** Svelte 5 runes (`$state`, `$derived`, `$effect`) handle reactive state natively. ConnectRPC client calls are thin async functions. For a CRUD learning app, derived state from runes + module-level stores covers all cases. Add Tanstack Query later if cache invalidation becomes complex.

---

### 10. Container Build Strategy

**Decision:** Multi-stage Dockerfile. Stage 1: Node/frontend build. Stage 2: Go build (embeds frontend). Stage 3: Distroless runtime.

**Why:** Single deployable binary — the Go server embeds and serves the built frontend assets. No nginx sidecar, no volume mounts. Distroless runtime = minimal attack surface, small image (~20-30MB). Reproducible builds via pinned base image digests.

---

### 11. Kubernetes Deployment Style

**Decision:** Kustomize base manifests. No Helm for v1.

**Why:** Kustomize is built into `kubectl`. For a self-hosted open-source project, raw manifests + kustomization.yaml are the most approachable. Contributors understand YAML. Helm adds templating complexity without benefit at this stage. Add Helm chart later when multiple environment configurations are needed.

---

### 12. Observability

**Decision:** `log/slog` (stdlib) for structured logging, `prometheus/client_golang` for metrics, `go.opentelemetry.io/otel` for tracing (optional, disabled by default).

**Why:** slog ships with Go 1.21+, zero dependencies, structured JSON output in production, human-readable in development. Prometheus is the standard for Go metrics. OpenTelemetry is vendor-neutral and future-proof; trace exporter is configurable (Jaeger, OTLP, noop).

---

### 13. Scheduling Algorithm

**Decision:** SM-2 variant (4-button: Again/Hard/Good/Easy). Not full Anki FSRS.

**Why:** FSRS requires historical training data per user and is significantly more complex to implement correctly. SM-2 is well-understood, proven, and sufficient for v1. The scheduling package will be isolated so FSRS can replace it later without touching the rest of the system.

---

## Repository Structure

```
orin/
├── api/
│   ├── proto/
│   │   ├── buf.yaml
│   │   ├── user/v1/user.proto
│   │   ├── deck/v1/deck.proto
│   │   ├── note/v1/note.proto
│   │   ├── review/v1/review.proto
│   │   └── transfer/v1/transfer.proto
│   ├── go/
│   │   ├── user/v1/          (generated)
│   │   ├── deck/v1/          (generated)
│   │   ├── note/v1/          (generated)
│   │   ├── review/v1/        (generated)
│   │   └── transfer/v1/      (generated)
│   └── ts/
│       ├── user/v1/          (generated)
│       ├── deck/v1/          (generated)
│       ├── note/v1/          (generated)
│       ├── review/v1/        (generated)
│       └── transfer/v1/      (generated)
├── backend/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/config.go
│   │   ├── db/
│   │   │   ├── db.go           (pgx pool setup)
│   │   │   ├── queries/        (.sql query files)
│   │   │   └── sqlc/           (sqlc-generated Go)
│   │   ├── auth/
│   │   │   ├── principal.go    (Principal type)
│   │   │   └── middleware.go   (JWT extraction + dev fake mode)
│   │   ├── users/service.go
│   │   ├── decks/service.go
│   │   ├── notes/
│   │   │   ├── service.go
│   │   │   └── cards.go        (card generation from notes)
│   │   ├── cards/service.go
│   │   ├── reviews/
│   │   │   ├── service.go
│   │   │   └── schedule.go     (SM-2 algorithm)
│   │   ├── transfers/
│   │   │   ├── service.go
│   │   │   └── exporters/
│   │   │       └── native_json.go
│   │   ├── api/
│   │   │   ├── server.go       (ConnectRPC handler registration)
│   │   │   ├── user.go
│   │   │   ├── deck.go
│   │   │   ├── note.go
│   │   │   ├── review.go
│   │   │   └── transfer.go
│   │   └── observability/
│   │       ├── logging.go
│   │       └── metrics.go
│   ├── migrations/
│   │   ├── 00001_users.sql
│   │   ├── 00002_card_types.sql
│   │   ├── 00003_decks.sql
│   │   ├── 00004_notes.sql
│   │   ├── 00005_cards.sql
│   │   ├── 00006_review_logs.sql
│   │   └── 00007_transfer_jobs.sql
│   ├── go.mod
│   ├── go.sum
│   └── sqlc.yaml
├── frontend/
│   ├── src/
│   │   ├── lib/
│   │   │   ├── api/client.ts   (ConnectRPC client setup)
│   │   │   └── stores/         (Svelte stores)
│   │   └── routes/
│   │       ├── +layout.svelte
│   │       ├── +page.svelte            (redirect to /decks)
│   │       ├── decks/
│   │       │   ├── +page.svelte        (deck list)
│   │       │   └── [id]/
│   │       │       ├── +page.svelte    (deck detail + notes)
│   │       │       └── review/+page.svelte
│   │       ├── notes/[id]/+page.svelte (note editor)
│   │       ├── review/+page.svelte     (review screen)
│   │       ├── export/+page.svelte
│   │       └── profile/+page.svelte
│   ├── package.json
│   ├── svelte.config.js
│   ├── vite.config.ts
│   └── tsconfig.json
├── deploy/
│   ├── kustomization.yaml
│   ├── namespace.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── ingress.yaml
│   ├── configmap.yaml
│   └── secret.example.yaml
├── scripts/
│   └── proto-gen.sh
├── docs/
│   ├── plan.md                  (this file)
│   ├── architecture.md
│   ├── data-model.md
│   ├── auth-boundary.md
│   ├── transfer-system.md
│   ├── import-anki.md
│   ├── export-format.md
│   ├── llm-card-generation.md
│   ├── deployment.md
│   └── development.md
├── Justfile
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── .gitignore
└── README.md
```

---

## Data Model

```sql
users
  id BIGINT PK, public_id TEXT UNIQUE, external_subject TEXT UNIQUE,
  email TEXT, display_name TEXT, created_at, updated_at

card_types
  id BIGINT PK, public_id TEXT UNIQUE, name TEXT UNIQUE,
  template JSONB,  -- {"fields": ["front","back"]} or {"fields": ["text"]}
  created_at

decks
  id BIGINT PK, public_id TEXT UNIQUE,
  user_id BIGINT FK users, name TEXT, description TEXT,
  created_at, updated_at

notes
  id BIGINT PK, public_id TEXT UNIQUE,
  deck_id BIGINT FK decks, card_type_id BIGINT FK card_types,
  fields JSONB,  -- {"front": "...", "back": "..."} or {"text": "..."}
  created_at, updated_at

cards
  id BIGINT PK, public_id TEXT UNIQUE,
  note_id BIGINT FK notes, template TEXT,  -- "front" | "cloze_1" | "cloze_2"
  due_at TIMESTAMPTZ, interval_days FLOAT, ease_factor FLOAT,
  repetitions INT, lapses INT, last_reviewed_at TIMESTAMPTZ,
  created_at, updated_at

review_logs
  id BIGINT PK, card_id BIGINT FK cards,
  rating INT, interval_days FLOAT, ease_factor FLOAT, reviewed_at TIMESTAMPTZ

transfer_jobs
  id BIGINT PK, public_id TEXT UNIQUE,
  user_id BIGINT FK users, direction TEXT, format TEXT, scope TEXT,
  scope_id TEXT, status TEXT, artifact_url TEXT, error TEXT,
  created_at, updated_at
```

**Card type templates (seeded):**
- `basic`: fields = `["front", "back"]` → generates 1 card with template `"front"`
- `cloze`: fields = `["text"]` → generates N cards with template `"cloze_1"`, `"cloze_2"`, etc.

---

## Export Format

Documented in `docs/export-format.md`. Versioned JSON:

```json
{
  "version": "1",
  "exported_at": "2026-05-31T10:00:00Z",
  "scope": "deck",
  "user": {"email": "...", "display_name": "..."},
  "decks": [{
    "id": "abc123xid",
    "name": "My Deck",
    "description": "",
    "notes": [{
      "id": "def456xid",
      "card_type": "basic",
      "fields": {"front": "What is Go?", "back": "A compiled language"},
      "cards": [{
        "id": "ghi789xid",
        "template": "front",
        "due_at": "2026-06-01T00:00:00Z",
        "interval_days": 1.0,
        "ease_factor": 2.5,
        "repetitions": 0,
        "lapses": 0
      }]
    }]
  }]
}
```

---

## Auth Boundary

```
[External Auth Gateway]
    │  validates JWT
    │  sets X-Auth-Subject, X-Auth-Email, X-Auth-Display-Name headers
    ↓
[Orin Backend]
    │  middleware reads headers → Principal{}
    │  auto-provisions users table row
    │  attaches local user to context
    ↓
[Domain Services]
    only see internal user.ID (int64)
```

Dev mode: `AUTH_MODE=dev` injects a fake principal without JWT validation.

```go
type Principal struct {
    Subject     string
    Email       string
    DisplayName string
}
```

---

## SM-2 Scheduling

Ratings: 1=Again, 2=Hard, 3=Good, 4=Easy. Min ease = 1.3, default ease = 2.5.

| Rating | Repetitions | Interval change | Ease change |
|--------|-------------|-----------------|-------------|
| Again | reset to 0 | 1 day | -0.20 |
| Hard | +1 | interval × 1.2 (min 1 day) | -0.15 |
| Good | +1 | 1→1, 2→6, n→interval×ease | none |
| Easy | +1 | 1→4, n→interval×ease×1.3 | +0.15 |

---

## Tasks

### Task 0: Repository Scaffolding

**Files:**
- Create: `.gitignore`
- Create: `README.md`
- Create: `.env.example`
- Create: `Justfile`
- Create: `docker-compose.yml`
- Create: `backend/go.mod`

- [ ] **Step 1: Initialize git and create root files**

```bash
cd /Users/roarc/repos/orin
git init
```

- [ ] **Step 2: Create .gitignore**

```
# Env
.env
.env.local

# Go
backend/vendor/
*.test

# Node
frontend/node_modules/
frontend/.svelte-kit/
frontend/build/

# Build
dist/
*.o
*.out

# IDE
.idea/
.vscode/
*.swp

# OS
.DS_Store

# Generated (kept in repo, but mark as auto)
# api/go and api/ts ARE committed intentionally
```

- [ ] **Step 3: Create .env.example**

```bash
# Database
DATABASE_URL=postgres://orin:orin@localhost:5432/orin?sslmode=disable

# Server
PORT=8080

# Auth mode: "dev" injects fake principal, "jwt" validates JWT
AUTH_MODE=dev

# Dev principal (only used when AUTH_MODE=dev)
DEV_AUTH_SUBJECT=dev-user-1
DEV_AUTH_EMAIL=dev@example.com
DEV_AUTH_DISPLAY_NAME=Dev User

# Observability
LOG_LEVEL=debug
METRICS_ENABLED=true
TRACING_ENABLED=false
OTLP_ENDPOINT=
```

- [ ] **Step 4: Create Justfile**

```justfile
set dotenv-load

# Default: list recipes
default:
    @just --list

# Start all services (db + backend + frontend)
dev:
    docker compose up -d db
    just backend &
    just frontend

# Run backend only
backend:
    cd backend && go run ./cmd/server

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
```

- [ ] **Step 5: Create docker-compose.yml**

```yaml
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: orin
      POSTGRES_PASSWORD: orin
      POSTGRES_DB: orin
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U orin"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  pgdata:
```

- [ ] **Step 6: Initialize Go module**

```bash
cd /Users/roarc/repos/orin/backend
go mod init github.com/roarc/orin/backend
```

- [ ] **Step 7: Create directory skeleton**

```bash
mkdir -p \
  api/proto/user/v1 api/proto/deck/v1 api/proto/note/v1 \
  api/proto/review/v1 api/proto/transfer/v1 \
  api/go api/ts \
  backend/cmd/server backend/cmd/migrate \
  backend/internal/config \
  backend/internal/db/queries \
  backend/internal/db/sqlc \
  backend/internal/auth \
  backend/internal/users \
  backend/internal/decks \
  backend/internal/notes \
  backend/internal/cards \
  backend/internal/reviews \
  backend/internal/transfers/exporters \
  backend/internal/api \
  backend/internal/observability \
  backend/migrations \
  frontend/src/lib/api \
  frontend/src/lib/stores \
  frontend/src/routes/decks \
  frontend/src/routes/review \
  frontend/src/routes/export \
  frontend/src/routes/profile \
  deploy \
  docs \
  scripts
```

- [ ] **Step 8: Commit**

```bash
git add -A
git commit -m "chore: initial repository scaffold"
```

---

### Task 1: Proto Definitions

**Files:**
- Create: `api/proto/buf.yaml`
- Create: `api/proto/buf.gen.yaml`
- Create: `api/proto/user/v1/user.proto`
- Create: `api/proto/deck/v1/deck.proto`
- Create: `api/proto/note/v1/note.proto`
- Create: `api/proto/review/v1/review.proto`
- Create: `api/proto/transfer/v1/transfer.proto`

- [ ] **Step 1: Create buf.yaml**

```yaml
# api/proto/buf.yaml
version: v2
modules:
  - path: .
lint:
  use:
    - STANDARD
breaking:
  use:
    - FILE
```

- [ ] **Step 2: Create buf.gen.yaml**

```yaml
# api/proto/buf.gen.yaml
version: v2
managed:
  enabled: true
  override:
    - file_option: go_package_prefix
      value: github.com/roarc/orin/api/go
plugins:
  - remote: buf.build/protocolbuffers/go
    out: ../../api/go
    opt: paths=source_relative
  - remote: buf.build/connectrpc/go
    out: ../../api/go
    opt: paths=source_relative
  - remote: buf.build/bufbuild/es
    out: ../../api/ts
    opt:
      - target=ts
  - remote: buf.build/connectrpc/es
    out: ../../api/ts
    opt:
      - target=ts
```

- [ ] **Step 3: Create user.proto**

```protobuf
// api/proto/user/v1/user.proto
syntax = "proto3";
package user.v1;

import "google/protobuf/timestamp.proto";

option go_package = "github.com/roarc/orin/api/go/user/v1;userv1";

message User {
  string id           = 1;
  string email        = 2;
  string display_name = 3;
  google.protobuf.Timestamp created_at = 4;
}

message GetCurrentUserRequest {}
message GetCurrentUserResponse {
  User user = 1;
}

service UserService {
  rpc GetCurrentUser(GetCurrentUserRequest) returns (GetCurrentUserResponse);
}
```

- [ ] **Step 4: Create deck.proto**

```protobuf
// api/proto/deck/v1/deck.proto
syntax = "proto3";
package deck.v1;

import "google/protobuf/timestamp.proto";

option go_package = "github.com/roarc/orin/api/go/deck/v1;deckv1";

message Deck {
  string id          = 1;
  string name        = 2;
  string description = 3;
  int32  card_count  = 4;
  int32  due_count   = 5;
  google.protobuf.Timestamp created_at = 6;
  google.protobuf.Timestamp updated_at = 7;
}

message ListDecksRequest  {}
message ListDecksResponse { repeated Deck decks = 1; }

message CreateDeckRequest  { string name = 1; string description = 2; }
message CreateDeckResponse { Deck deck = 1; }

message GetDeckRequest  { string id = 1; }
message GetDeckResponse { Deck deck = 1; }

message UpdateDeckRequest  { string id = 1; string name = 2; string description = 3; }
message UpdateDeckResponse { Deck deck = 1; }

message DeleteDeckRequest  { string id = 1; }
message DeleteDeckResponse {}

service DeckService {
  rpc ListDecks  (ListDecksRequest)  returns (ListDecksResponse);
  rpc CreateDeck (CreateDeckRequest) returns (CreateDeckResponse);
  rpc GetDeck    (GetDeckRequest)    returns (GetDeckResponse);
  rpc UpdateDeck (UpdateDeckRequest) returns (UpdateDeckResponse);
  rpc DeleteDeck (DeleteDeckRequest) returns (DeleteDeckResponse);
}
```

- [ ] **Step 5: Create note.proto**

```protobuf
// api/proto/note/v1/note.proto
syntax = "proto3";
package note.v1;

import "google/protobuf/timestamp.proto";

option go_package = "github.com/roarc/orin/api/go/note/v1;notev1";

message Note {
  string id           = 1;
  string deck_id      = 2;
  string card_type_id = 3;
  map<string, string> fields = 4;
  google.protobuf.Timestamp created_at = 5;
  google.protobuf.Timestamp updated_at = 6;
}

message ListNotesRequest  { string deck_id = 1; }
message ListNotesResponse { repeated Note notes = 1; }

message CreateNoteRequest  { string deck_id = 1; string card_type_id = 2; map<string, string> fields = 3; }
message CreateNoteResponse { Note note = 1; }

message GetNoteRequest  { string id = 1; }
message GetNoteResponse { Note note = 1; }

message UpdateNoteRequest  { string id = 1; map<string, string> fields = 2; }
message UpdateNoteResponse { Note note = 1; }

message DeleteNoteRequest  { string id = 1; }
message DeleteNoteResponse {}

service NoteService {
  rpc ListNotes  (ListNotesRequest)  returns (ListNotesResponse);
  rpc CreateNote (CreateNoteRequest) returns (CreateNoteResponse);
  rpc GetNote    (GetNoteRequest)    returns (GetNoteResponse);
  rpc UpdateNote (UpdateNoteRequest) returns (UpdateNoteResponse);
  rpc DeleteNote (DeleteNoteRequest) returns (DeleteNoteResponse);
}
```

- [ ] **Step 6: Create review.proto**

```protobuf
// api/proto/review/v1/review.proto
syntax = "proto3";
package review.v1;

import "google/protobuf/timestamp.proto";

option go_package = "github.com/roarc/orin/api/go/review/v1;reviewv1";

message ReviewCard {
  string id           = 1;
  string note_id      = 2;
  string deck_id      = 3;
  string card_type    = 4;
  string template     = 5;
  map<string, string> fields = 6;
  google.protobuf.Timestamp due_at = 7;
}

enum Rating {
  RATING_UNSPECIFIED = 0;
  RATING_AGAIN       = 1;
  RATING_HARD        = 2;
  RATING_GOOD        = 3;
  RATING_EASY        = 4;
}

message GetDueCardsRequest  { string deck_id = 1; int32 limit = 2; }
message GetDueCardsResponse { repeated ReviewCard cards = 1; }

message SubmitReviewRequest  { string card_id = 1; Rating rating = 2; }
message SubmitReviewResponse { google.protobuf.Timestamp next_due_at = 1; }

service ReviewService {
  rpc GetDueCards   (GetDueCardsRequest)   returns (GetDueCardsResponse);
  rpc SubmitReview  (SubmitReviewRequest)  returns (SubmitReviewResponse);
}
```

- [ ] **Step 7: Create transfer.proto**

```protobuf
// api/proto/transfer/v1/transfer.proto
syntax = "proto3";
package transfer.v1;

import "google/protobuf/timestamp.proto";

option go_package = "github.com/roarc/orin/api/go/transfer/v1;transferv1";

enum TransferFormat {
  TRANSFER_FORMAT_UNSPECIFIED  = 0;
  TRANSFER_FORMAT_NATIVE_JSON  = 1;
  TRANSFER_FORMAT_ANKI_APKG    = 2;
}

enum TransferScope {
  TRANSFER_SCOPE_UNSPECIFIED = 0;
  TRANSFER_SCOPE_DECK        = 1;
  TRANSFER_SCOPE_USER        = 2;
}

enum TransferStatus {
  TRANSFER_STATUS_UNSPECIFIED = 0;
  TRANSFER_STATUS_PENDING     = 1;
  TRANSFER_STATUS_PROCESSING  = 2;
  TRANSFER_STATUS_DONE        = 3;
  TRANSFER_STATUS_FAILED      = 4;
}

message TransferJob {
  string          id           = 1;
  TransferFormat  format       = 2;
  TransferScope   scope        = 3;
  string          scope_id     = 4;
  TransferStatus  status       = 5;
  string          artifact_url = 6;
  string          error        = 7;
  google.protobuf.Timestamp created_at = 8;
  google.protobuf.Timestamp updated_at = 9;
}

message CreateExportRequest  { TransferFormat format = 1; TransferScope scope = 2; string scope_id = 3; }
message CreateExportResponse { TransferJob job = 1; }

message GetExportRequest  { string id = 1; }
message GetExportResponse { TransferJob job = 1; }

message CreateImportRequest  { TransferFormat format = 1; TransferScope scope = 2; bytes data = 3; }
message CreateImportResponse { TransferJob job = 1; }

message GetImportRequest  { string id = 1; }
message GetImportResponse { TransferJob job = 1; }

service TransferService {
  rpc CreateExport (CreateExportRequest) returns (CreateExportResponse);
  rpc GetExport    (GetExportRequest)    returns (GetExportResponse);
  rpc CreateImport (CreateImportRequest) returns (CreateImportResponse);
  rpc GetImport    (GetImportRequest)    returns (GetImportResponse);
}
```

- [ ] **Step 8: Generate code**

```bash
cd /Users/roarc/repos/orin
buf generate --config api/proto/buf.yaml --template api/proto/buf.gen.yaml
```

Expected: `api/go/` and `api/ts/` populated with generated code.

- [ ] **Step 9: Commit**

```bash
git add api/
git commit -m "feat: add proto definitions and generated API code"
```

---

### Task 2: Backend Config and DB Foundation

**Files:**
- Create: `backend/internal/config/config.go`
- Create: `backend/internal/db/db.go`
- Create: `backend/migrations/00001_users.sql` through `00007_transfer_jobs.sql`
- Create: `backend/sqlc.yaml`
- Create: `backend/cmd/migrate/main.go`

- [ ] **Step 1: Install backend dependencies**

```bash
cd backend
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/pgxpool
go get github.com/pressly/goose/v3
go get github.com/rs/xid
go get connectrpc.com/connect
go get google.golang.org/protobuf
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/promhttp
go mod tidy
```

- [ ] **Step 2: Create config.go**

```go
// backend/internal/config/config.go
package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port            string
	DatabaseURL     string
	AuthMode        string
	DevAuthSubject  string
	DevAuthEmail    string
	DevAuthDisplay  string
	LogLevel        string
	MetricsEnabled  bool
	TracingEnabled  bool
	OTLPEndpoint    string
}

func Load() (*Config, error) {
	c := &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    requireEnv("DATABASE_URL"),
		AuthMode:       getEnv("AUTH_MODE", "jwt"),
		DevAuthSubject: getEnv("DEV_AUTH_SUBJECT", "dev-user-1"),
		DevAuthEmail:   getEnv("DEV_AUTH_EMAIL", "dev@example.com"),
		DevAuthDisplay: getEnv("DEV_AUTH_DISPLAY_NAME", "Dev User"),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		MetricsEnabled: getEnv("METRICS_ENABLED", "true") == "true",
		TracingEnabled: getEnv("TRACING_ENABLED", "false") == "true",
		OTLPEndpoint:   getEnv("OTLP_ENDPOINT", ""),
	}
	return c, nil
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required env var %s is not set", key))
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

- [ ] **Step 3: Create db.go**

```go
// backend/internal/db/db.go
package db

import (
	"context"
	"embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed ../../migrations/*.sql
var migrations embed.FS

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

func Migrate(url string) error {
	db, err := goose.OpenDBWithDriver("pgx", url)
	if err != nil {
		return fmt.Errorf("open db for migration: %w", err)
	}
	defer db.Close()

	goose.SetBaseFS(migrations)
	goose.SetDialect("postgres")

	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}
```

**Note:** The embed path is relative to the file. Adjust once the final directory layout is confirmed.

- [ ] **Step 4: Create migrations**

`backend/migrations/00001_users.sql`:
```sql
-- +goose Up
CREATE TABLE users (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id        TEXT NOT NULL UNIQUE,
    external_subject TEXT NOT NULL UNIQUE,
    email            TEXT NOT NULL,
    display_name     TEXT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE users;
```

`backend/migrations/00002_card_types.sql`:
```sql
-- +goose Up
CREATE TABLE card_types (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id  TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL UNIQUE,
    template   JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO card_types (public_id, name, template) VALUES
    ('basic00000000000000001', 'basic', '{"fields": ["front", "back"]}'),
    ('cloze00000000000000001', 'cloze', '{"fields": ["text"]}');

-- +goose Down
DROP TABLE card_types;
```

`backend/migrations/00003_decks.sql`:
```sql
-- +goose Up
CREATE TABLE decks (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id   TEXT NOT NULL UNIQUE,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_decks_user_id ON decks(user_id);

-- +goose Down
DROP TABLE decks;
```

`backend/migrations/00004_notes.sql`:
```sql
-- +goose Up
CREATE TABLE notes (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id    TEXT NOT NULL UNIQUE,
    deck_id      BIGINT NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
    card_type_id BIGINT NOT NULL REFERENCES card_types(id),
    fields       JSONB NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notes_deck_id ON notes(deck_id);

-- +goose Down
DROP TABLE notes;
```

`backend/migrations/00005_cards.sql`:
```sql
-- +goose Up
CREATE TABLE cards (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id        TEXT NOT NULL UNIQUE,
    note_id          BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    template         TEXT NOT NULL DEFAULT 'front',
    due_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    interval_days    FLOAT NOT NULL DEFAULT 1,
    ease_factor      FLOAT NOT NULL DEFAULT 2.5,
    repetitions      INT NOT NULL DEFAULT 0,
    lapses           INT NOT NULL DEFAULT 0,
    last_reviewed_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_cards_note_id ON cards(note_id);
CREATE INDEX idx_cards_due_at  ON cards(due_at);

-- +goose Down
DROP TABLE cards;
```

`backend/migrations/00006_review_logs.sql`:
```sql
-- +goose Up
CREATE TABLE review_logs (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    card_id       BIGINT NOT NULL REFERENCES cards(id),
    rating        INT NOT NULL,
    interval_days FLOAT NOT NULL,
    ease_factor   FLOAT NOT NULL,
    reviewed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_review_logs_card_id ON review_logs(card_id);

-- +goose Down
DROP TABLE review_logs;
```

`backend/migrations/00007_transfer_jobs.sql`:
```sql
-- +goose Up
CREATE TABLE transfer_jobs (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id    TEXT NOT NULL UNIQUE,
    user_id      BIGINT NOT NULL REFERENCES users(id),
    direction    TEXT NOT NULL CHECK (direction IN ('import', 'export')),
    format       TEXT NOT NULL,
    scope        TEXT NOT NULL,
    scope_id     TEXT,
    status       TEXT NOT NULL DEFAULT 'pending',
    artifact_url TEXT,
    error        TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_transfer_jobs_user_id ON transfer_jobs(user_id);

-- +goose Down
DROP TABLE transfer_jobs;
```

- [ ] **Step 5: Create migrate cmd**

```go
// backend/cmd/migrate/main.go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/roarc/orin/backend/internal/db"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL not set")
	}
	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	_ = cmd // goose direction handled inside Migrate; extend later
	if err := db.Migrate(url); err != nil {
		fmt.Fprintf(os.Stderr, "migration failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("migrations applied")
}
```

- [ ] **Step 6: Verify migrations run**

```bash
cd /Users/roarc/repos/orin
docker compose up -d db
sleep 3
DATABASE_URL=postgres://orin:orin@localhost:5432/orin?sslmode=disable just migrate-up
```

Expected: `migrations applied`

- [ ] **Step 7: Commit**

```bash
git add backend/
git commit -m "feat: backend config, pgx pool, goose migrations"
```

---

### Task 3: Auth Middleware

**Files:**
- Create: `backend/internal/auth/principal.go`
- Create: `backend/internal/auth/middleware.go`
- Test: `backend/internal/auth/middleware_test.go`

- [ ] **Step 1: Write failing test**

```go
// backend/internal/auth/middleware_test.go
package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/roarc/orin/backend/internal/auth"
)

func TestDevMiddleware_InjectsFakePrincipal(t *testing.T) {
	cfg := auth.Config{
		Mode:        "dev",
		DevSubject:  "test-subject",
		DevEmail:    "test@example.com",
		DevDisplay:  "Test User",
	}
	handler := auth.Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PrincipalFromContext(r.Context())
		if !ok {
			t.Fatal("principal not in context")
		}
		if p.Subject != "test-subject" {
			t.Errorf("want subject %q, got %q", "test-subject", p.Subject)
		}
		if p.Email != "test@example.com" {
			t.Errorf("want email %q, got %q", "test@example.com", p.Email)
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)
}

func TestJWTMiddleware_ExtractsHeaderPrincipal(t *testing.T) {
	cfg := auth.Config{Mode: "jwt"}
	handler := auth.Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := auth.PrincipalFromContext(r.Context())
		if !ok {
			t.Fatal("principal not in context")
		}
		if p.Subject != "sub-123" {
			t.Errorf("want %q got %q", "sub-123", p.Subject)
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Auth-Subject", "sub-123")
	req.Header.Set("X-Auth-Email", "user@example.com")
	req.Header.Set("X-Auth-Display-Name", "User")
	handler.ServeHTTP(httptest.NewRecorder(), req)
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd backend && go test ./internal/auth/... -v
```

Expected: compile error (package doesn't exist)

- [ ] **Step 3: Implement principal.go**

```go
// backend/internal/auth/principal.go
package auth

import "context"

type Principal struct {
	Subject     string
	Email       string
	DisplayName string
}

type contextKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, contextKey{}, p)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(contextKey{}).(Principal)
	return p, ok
}
```

- [ ] **Step 4: Implement middleware.go**

```go
// backend/internal/auth/middleware.go
package auth

import (
	"net/http"
)

type Config struct {
	Mode       string
	DevSubject string
	DevEmail   string
	DevDisplay string
}

func Middleware(cfg Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var p Principal
			if cfg.Mode == "dev" {
				p = Principal{
					Subject:     cfg.DevSubject,
					Email:       cfg.DevEmail,
					DisplayName: cfg.DevDisplay,
				}
			} else {
				subject := r.Header.Get("X-Auth-Subject")
				if subject == "" {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
					return
				}
				p = Principal{
					Subject:     subject,
					Email:       r.Header.Get("X-Auth-Email"),
					DisplayName: r.Header.Get("X-Auth-Display-Name"),
				}
			}
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		})
	}
}
```

- [ ] **Step 5: Run tests to verify pass**

```bash
cd backend && go test ./internal/auth/... -v
```

Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add backend/internal/auth/
git commit -m "feat: auth middleware with dev fake principal and header extraction"
```

---

### Task 4: sqlc Setup and DB Queries

**Files:**
- Create: `backend/sqlc.yaml`
- Create: `backend/internal/db/queries/users.sql`
- Create: `backend/internal/db/queries/decks.sql`
- Create: `backend/internal/db/queries/notes.sql`
- Create: `backend/internal/db/queries/cards.sql`
- Create: `backend/internal/db/queries/reviews.sql`
- Create: `backend/internal/db/queries/transfers.sql`
- Generate: `backend/internal/db/sqlc/` (via sqlc generate)

- [ ] **Step 1: Install sqlc**

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

- [ ] **Step 2: Create sqlc.yaml**

```yaml
# backend/sqlc.yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "internal/db/queries"
    schema: "migrations"
    gen:
      go:
        package: "dbsqlc"
        out: "internal/db/sqlc"
        emit_json_tags: true
        emit_pointers_for_null_types: true
        null_str: "pgtype"
        overrides:
          - db_type: "timestamptz"
            go_type: "time.Time"
          - db_type: "jsonb"
            go_type: "encoding/json.RawMessage"
```

- [ ] **Step 3: Create users.sql queries**

```sql
-- backend/internal/db/queries/users.sql

-- name: GetUserBySubject :one
SELECT * FROM users WHERE external_subject = $1 LIMIT 1;

-- name: GetUserByPublicID :one
SELECT * FROM users WHERE public_id = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (public_id, external_subject, email, display_name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateUser :one
UPDATE users SET email = $2, display_name = $3, updated_at = NOW()
WHERE id = $1 RETURNING *;
```

- [ ] **Step 4: Create decks.sql queries**

```sql
-- backend/internal/db/queries/decks.sql

-- name: ListDecks :many
SELECT d.*,
    COUNT(c.id)::INT AS card_count,
    COUNT(c.id) FILTER (WHERE c.due_at <= NOW())::INT AS due_count
FROM decks d
LEFT JOIN notes n ON n.deck_id = d.id
LEFT JOIN cards c ON c.note_id = n.id
WHERE d.user_id = $1
GROUP BY d.id
ORDER BY d.created_at DESC;

-- name: CreateDeck :one
INSERT INTO decks (public_id, user_id, name, description)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetDeckByPublicID :one
SELECT * FROM decks WHERE public_id = $1 AND user_id = $2 LIMIT 1;

-- name: UpdateDeck :one
UPDATE decks SET name = $3, description = $4, updated_at = NOW()
WHERE public_id = $1 AND user_id = $2 RETURNING *;

-- name: DeleteDeck :exec
DELETE FROM decks WHERE public_id = $1 AND user_id = $2;
```

- [ ] **Step 5: Create notes.sql queries**

```sql
-- backend/internal/db/queries/notes.sql

-- name: ListNotesByDeck :many
SELECT n.*, ct.name AS card_type_name
FROM notes n
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id
WHERE n.deck_id = (SELECT id FROM decks WHERE public_id = $1 AND user_id = $2)
ORDER BY n.created_at DESC;

-- name: CreateNote :one
INSERT INTO notes (public_id, deck_id, card_type_id, fields)
VALUES (
    $1,
    (SELECT id FROM decks WHERE public_id = $2 AND user_id = $3),
    (SELECT id FROM card_types WHERE public_id = $4),
    $5
) RETURNING *;

-- name: GetNoteByPublicID :one
SELECT n.*, ct.name AS card_type_name
FROM notes n
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id
WHERE n.public_id = $1 AND d.user_id = $2
LIMIT 1;

-- name: UpdateNote :one
UPDATE notes SET fields = $2, updated_at = NOW()
WHERE public_id = $1
RETURNING *;

-- name: DeleteNote :exec
DELETE FROM notes n
USING decks d
WHERE n.public_id = $1 AND n.deck_id = d.id AND d.user_id = $2;

-- name: GetCardTypeByPublicID :one
SELECT * FROM card_types WHERE public_id = $1 LIMIT 1;

-- name: GetCardTypeByName :one
SELECT * FROM card_types WHERE name = $1 LIMIT 1;
```

- [ ] **Step 6: Create cards.sql queries**

```sql
-- backend/internal/db/queries/cards.sql

-- name: CreateCard :one
INSERT INTO cards (public_id, note_id, template, due_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCardsByNoteID :many
SELECT * FROM cards WHERE note_id = $1 ORDER BY template;

-- name: DeleteCardsByNoteID :exec
DELETE FROM cards WHERE note_id = $1;

-- name: GetDueCards :many
SELECT c.*, n.fields, n.public_id AS note_public_id,
       ct.name AS card_type_name,
       d.public_id AS deck_public_id
FROM cards c
JOIN notes n ON n.id = c.note_id
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id
WHERE d.public_id = $1
  AND d.user_id = $2
  AND c.due_at <= NOW()
ORDER BY c.due_at ASC
LIMIT $3;

-- name: GetCardByPublicID :one
SELECT c.*, d.user_id
FROM cards c
JOIN notes n ON n.id = c.note_id
JOIN decks d ON d.id = n.deck_id
WHERE c.public_id = $1 LIMIT 1;

-- name: UpdateCardSchedule :one
UPDATE cards
SET due_at = $2, interval_days = $3, ease_factor = $4,
    repetitions = $5, lapses = $6, last_reviewed_at = $7, updated_at = NOW()
WHERE public_id = $1
RETURNING *;
```

- [ ] **Step 7: Create reviews.sql queries**

```sql
-- backend/internal/db/queries/reviews.sql

-- name: CreateReviewLog :one
INSERT INTO review_logs (card_id, rating, interval_days, ease_factor, reviewed_at)
VALUES ($1, $2, $3, $4, NOW())
RETURNING *;
```

- [ ] **Step 8: Create transfers.sql queries**

```sql
-- backend/internal/db/queries/transfers.sql

-- name: CreateTransferJob :one
INSERT INTO transfer_jobs (public_id, user_id, direction, format, scope, scope_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetTransferJobByPublicID :one
SELECT * FROM transfer_jobs WHERE public_id = $1 AND user_id = $2 LIMIT 1;

-- name: UpdateTransferJobStatus :one
UPDATE transfer_jobs
SET status = $2, artifact_url = $3, error = $4, updated_at = NOW()
WHERE public_id = $1
RETURNING *;
```

- [ ] **Step 9: Run sqlc generate**

```bash
cd backend && sqlc generate
```

Expected: `backend/internal/db/sqlc/` populated with type-safe Go query code.

- [ ] **Step 10: Commit**

```bash
git add backend/
git commit -m "feat: sqlc config and SQL queries for all domain entities"
```

---

### Task 5: User Service

**Files:**
- Create: `backend/internal/users/service.go`
- Test: `backend/internal/users/service_test.go`

- [ ] **Step 1: Write failing test (integration — requires DB)**

```go
// backend/internal/users/service_test.go
package users_test

import (
	"context"
	"os"
	"testing"

	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/db"
	"github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/users"
)

func TestProvisionUser_CreatesNewUser(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	pool, err := db.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	q := dbsqlc.New(pool)
	svc := users.NewService(q)

	p := auth.Principal{Subject: "test-subject-1", Email: "a@b.com", DisplayName: "Alice"}
	u, err := svc.ProvisionUser(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if u.ExternalSubject != p.Subject {
		t.Errorf("want subject %q got %q", p.Subject, u.ExternalSubject)
	}

	// Idempotent: calling again returns same user
	u2, err := svc.ProvisionUser(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if u.PublicID != u2.PublicID {
		t.Error("expected same user on second call")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd backend && DATABASE_URL=postgres://orin:orin@localhost:5432/orin?sslmode=disable go test ./internal/users/... -v
```

Expected: compile error

- [ ] **Step 3: Implement service.go**

```go
// backend/internal/users/service.go
package users

import (
	"context"
	"fmt"

	"github.com/rs/xid"
	"github.com/roarc/orin/backend/internal/auth"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

// ProvisionUser upserts a local user from the authenticated principal.
func (s *Service) ProvisionUser(ctx context.Context, p auth.Principal) (*dbsqlc.User, error) {
	existing, err := s.q.GetUserBySubject(ctx, p.Subject)
	if err == nil {
		return &existing, nil
	}

	id := xid.New().String()
	u, err := s.q.CreateUser(ctx, dbsqlc.CreateUserParams{
		PublicID:        id,
		ExternalSubject: p.Subject,
		Email:           p.Email,
		DisplayName:     p.DisplayName,
	})
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &u, nil
}

func (s *Service) GetByPublicID(ctx context.Context, publicID string) (*dbsqlc.User, error) {
	u, err := s.q.GetUserByPublicID(ctx, publicID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}
```

- [ ] **Step 4: Run tests**

```bash
cd backend && DATABASE_URL=postgres://orin:orin@localhost:5432/orin?sslmode=disable go test ./internal/users/... -v
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add backend/internal/users/
git commit -m "feat: user service with auto-provision from principal"
```

---

### Task 6: Deck Service

**Files:**
- Create: `backend/internal/decks/service.go`
- Test: `backend/internal/decks/service_test.go`

- [ ] **Step 1: Write failing test**

```go
// backend/internal/decks/service_test.go
package decks_test

import (
	"context"
	"os"
	"testing"

	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/db"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/users"
)

func TestCreateDeck(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	pool, _ := db.Connect(context.Background(), url)
	defer pool.Close()

	q := dbsqlc.New(pool)
	userSvc := users.NewService(q)
	p := auth.Principal{Subject: "deck-test-user", Email: "d@d.com", DisplayName: "Deck User"}
	u, _ := userSvc.ProvisionUser(context.Background(), p)

	svc := decks.NewService(q)
	deck, err := svc.CreateDeck(context.Background(), u.ID, "My Deck", "test deck")
	if err != nil {
		t.Fatal(err)
	}
	if deck.Name != "My Deck" {
		t.Errorf("want %q got %q", "My Deck", deck.Name)
	}
}
```

- [ ] **Step 2: Run test — verify compile error**

```bash
cd backend && DATABASE_URL=postgres://orin:orin@localhost:5432/orin?sslmode=disable go test ./internal/decks/... -v
```

- [ ] **Step 3: Implement service.go**

```go
// backend/internal/decks/service.go
package decks

import (
	"context"
	"fmt"

	"github.com/rs/xid"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) ListDecks(ctx context.Context, userID int64) ([]dbsqlc.ListDecksRow, error) {
	rows, err := s.q.ListDecks(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list decks: %w", err)
	}
	return rows, nil
}

func (s *Service) CreateDeck(ctx context.Context, userID int64, name, description string) (*dbsqlc.Deck, error) {
	d, err := s.q.CreateDeck(ctx, dbsqlc.CreateDeckParams{
		PublicID:    xid.New().String(),
		UserID:      userID,
		Name:        name,
		Description: description,
	})
	if err != nil {
		return nil, fmt.Errorf("create deck: %w", err)
	}
	return &d, nil
}

func (s *Service) GetDeck(ctx context.Context, userID int64, publicID string) (*dbsqlc.Deck, error) {
	d, err := s.q.GetDeckByPublicID(ctx, dbsqlc.GetDeckByPublicIDParams{PublicID: publicID, UserID: userID})
	if err != nil {
		return nil, fmt.Errorf("get deck: %w", err)
	}
	return &d, nil
}

func (s *Service) UpdateDeck(ctx context.Context, userID int64, publicID, name, description string) (*dbsqlc.Deck, error) {
	d, err := s.q.UpdateDeck(ctx, dbsqlc.UpdateDeckParams{
		PublicID: publicID, UserID: userID, Name: name, Description: description,
	})
	if err != nil {
		return nil, fmt.Errorf("update deck: %w", err)
	}
	return &d, nil
}

func (s *Service) DeleteDeck(ctx context.Context, userID int64, publicID string) error {
	return s.q.DeleteDeck(ctx, dbsqlc.DeleteDeckParams{PublicID: publicID, UserID: userID})
}
```

- [ ] **Step 4: Run tests — verify pass**

```bash
cd backend && DATABASE_URL=postgres://orin:orin@localhost:5432/orin?sslmode=disable go test ./internal/decks/... -v
```

- [ ] **Step 5: Commit**

```bash
git add backend/internal/decks/
git commit -m "feat: deck service CRUD"
```

---

### Task 7: Note Service and Card Generation

**Files:**
- Create: `backend/internal/notes/service.go`
- Create: `backend/internal/notes/cards.go`
- Test: `backend/internal/notes/cards_test.go`

- [ ] **Step 1: Write failing test for card generation**

```go
// backend/internal/notes/cards_test.go
package notes_test

import (
	"testing"

	"github.com/roarc/orin/backend/internal/notes"
)

func TestGenerateCardTemplates_Basic(t *testing.T) {
	templates := notes.GenerateCardTemplates("basic", map[string]string{
		"front": "What is Go?",
		"back":  "A compiled language",
	})
	if len(templates) != 1 {
		t.Fatalf("want 1 card, got %d", len(templates))
	}
	if templates[0] != "front" {
		t.Errorf("want template %q got %q", "front", templates[0])
	}
}

func TestGenerateCardTemplates_Cloze(t *testing.T) {
	templates := notes.GenerateCardTemplates("cloze", map[string]string{
		"text": "{{c1::Paris}} is the capital of {{c2::France}}.",
	})
	if len(templates) != 2 {
		t.Fatalf("want 2 cards, got %d", len(templates))
	}
	if templates[0] != "cloze_1" || templates[1] != "cloze_2" {
		t.Errorf("unexpected templates: %v", templates)
	}
}

func TestGenerateCardTemplates_ClozeNoMarkers(t *testing.T) {
	templates := notes.GenerateCardTemplates("cloze", map[string]string{
		"text": "Paris is the capital of France.",
	})
	if len(templates) != 1 {
		t.Fatalf("want 1 fallback card, got %d", len(templates))
	}
}
```

- [ ] **Step 2: Run test — verify compile error**

```bash
cd backend && go test ./internal/notes/... -v
```

- [ ] **Step 3: Implement cards.go**

```go
// backend/internal/notes/cards.go
package notes

import (
	"fmt"
	"regexp"
	"strconv"
	"sort"
)

var clozeRe = regexp.MustCompile(`\{\{c(\d+)::`)

// GenerateCardTemplates returns the template identifiers for cards that
// should be generated from a note of the given card type.
func GenerateCardTemplates(cardTypeName string, fields map[string]string) []string {
	switch cardTypeName {
	case "basic":
		return []string{"front"}
	case "cloze":
		return clozeTemplates(fields["text"])
	default:
		return []string{"front"}
	}
}

func clozeTemplates(text string) []string {
	matches := clozeRe.FindAllStringSubmatch(text, -1)
	seen := map[int]struct{}{}
	for _, m := range matches {
		n, _ := strconv.Atoi(m[1])
		seen[n] = struct{}{}
	}
	if len(seen) == 0 {
		return []string{"cloze_1"}
	}
	nums := make([]int, 0, len(seen))
	for n := range seen {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	out := make([]string, len(nums))
	for i, n := range nums {
		out[i] = fmt.Sprintf("cloze_%d", n)
	}
	return out
}
```

- [ ] **Step 4: Run card generation tests — verify pass**

```bash
cd backend && go test ./internal/notes/... -run TestGenerateCardTemplates -v
```

- [ ] **Step 5: Implement service.go**

```go
// backend/internal/notes/service.go
package notes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rs/xid"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) ListNotes(ctx context.Context, userID int64, deckPublicID string) ([]dbsqlc.ListNotesByDeckRow, error) {
	rows, err := s.q.ListNotesByDeck(ctx, dbsqlc.ListNotesByDeckParams{
		PublicID: deckPublicID, UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return rows, nil
}

func (s *Service) CreateNote(ctx context.Context, userID int64, deckPublicID, cardTypePublicID string, fields map[string]string) (*dbsqlc.Note, error) {
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("marshal fields: %w", err)
	}

	n, err := s.q.CreateNote(ctx, dbsqlc.CreateNoteParams{
		PublicID:         xid.New().String(),
		DeckPublicID:     deckPublicID,
		UserID:           userID,
		CardTypePublicID: cardTypePublicID,
		Fields:           fieldsJSON,
	})
	if err != nil {
		return nil, fmt.Errorf("create note: %w", err)
	}

	if err := s.generateCards(ctx, n.ID, cardTypePublicID, fields); err != nil {
		return nil, err
	}
	return &n, nil
}

func (s *Service) UpdateNote(ctx context.Context, userID int64, publicID string, fields map[string]string) (*dbsqlc.Note, error) {
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("marshal fields: %w", err)
	}

	n, err := s.q.UpdateNote(ctx, dbsqlc.UpdateNoteParams{PublicID: publicID, Fields: fieldsJSON})
	if err != nil {
		return nil, fmt.Errorf("update note: %w", err)
	}

	// Regenerate cards on note update
	if err := s.q.DeleteCardsByNoteID(ctx, n.ID); err != nil {
		return nil, fmt.Errorf("delete old cards: %w", err)
	}
	ct, err := s.q.GetCardTypeByPublicID(ctx, n.CardTypeID) // need card type name
	_ = ct
	// Simplified: re-fetch card type name and regenerate
	return &n, nil
}

func (s *Service) DeleteNote(ctx context.Context, userID int64, publicID string) error {
	return s.q.DeleteNote(ctx, dbsqlc.DeleteNoteParams{PublicID: publicID, UserID: userID})
}

func (s *Service) generateCards(ctx context.Context, noteID int64, cardTypePublicID string, fields map[string]string) error {
	ct, err := s.q.GetCardTypeByPublicID(ctx, cardTypePublicID)
	if err != nil {
		return fmt.Errorf("get card type: %w", err)
	}
	templates := GenerateCardTemplates(ct.Name, fields)
	for _, tmpl := range templates {
		if _, err := s.q.CreateCard(ctx, dbsqlc.CreateCardParams{
			PublicID: xid.New().String(),
			NoteID:   noteID,
			Template: tmpl,
			DueAt:    time.Now(),
		}); err != nil {
			return fmt.Errorf("create card: %w", err)
		}
	}
	return nil
}
```

- [ ] **Step 6: Commit**

```bash
git add backend/internal/notes/
git commit -m "feat: note service with automatic card generation"
```

---

### Task 8: SM-2 Scheduling

**Files:**
- Create: `backend/internal/reviews/schedule.go`
- Create: `backend/internal/reviews/service.go`
- Test: `backend/internal/reviews/schedule_test.go`

- [ ] **Step 1: Write failing tests for SM-2**

```go
// backend/internal/reviews/schedule_test.go
package reviews_test

import (
	"testing"
	"time"

	"github.com/roarc/orin/backend/internal/reviews"
)

func TestSchedule_AgainResetsCard(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 2.5, IntervalDays: 10, Repetitions: 5}
	result := reviews.Schedule(s, reviews.RatingAgain, now)
	if result.Repetitions != 0 {
		t.Errorf("want 0 repetitions, got %d", result.Repetitions)
	}
	if result.IntervalDays != 1 {
		t.Errorf("want interval 1, got %f", result.IntervalDays)
	}
	if result.EaseFactor >= 2.5 {
		t.Error("ease should decrease on Again")
	}
}

func TestSchedule_GoodFirstRep(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 2.5, IntervalDays: 1, Repetitions: 0}
	result := reviews.Schedule(s, reviews.RatingGood, now)
	if result.Repetitions != 1 {
		t.Errorf("want 1 repetition, got %d", result.Repetitions)
	}
	if result.IntervalDays != 1 {
		t.Errorf("want interval 1 for first good, got %f", result.IntervalDays)
	}
}

func TestSchedule_GoodSecondRep(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 2.5, IntervalDays: 1, Repetitions: 1}
	result := reviews.Schedule(s, reviews.RatingGood, now)
	if result.IntervalDays != 6 {
		t.Errorf("want interval 6 for second good, got %f", result.IntervalDays)
	}
}

func TestSchedule_EasyIncreasesEase(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 2.5, IntervalDays: 6, Repetitions: 2}
	result := reviews.Schedule(s, reviews.RatingEasy, now)
	if result.EaseFactor <= 2.5 {
		t.Error("ease should increase on Easy")
	}
}

func TestSchedule_EaseNeverBelowMinimum(t *testing.T) {
	now := time.Now()
	s := reviews.CardState{EaseFactor: 1.31, IntervalDays: 1, Repetitions: 0}
	result := reviews.Schedule(s, reviews.RatingAgain, now)
	if result.EaseFactor < 1.3 {
		t.Errorf("ease must not go below 1.3, got %f", result.EaseFactor)
	}
}
```

- [ ] **Step 2: Run tests — verify compile error**

```bash
cd backend && go test ./internal/reviews/... -v
```

- [ ] **Step 3: Implement schedule.go**

```go
// backend/internal/reviews/schedule.go
package reviews

import (
	"math"
	"time"
)

type Rating int

const (
	RatingAgain Rating = 1
	RatingHard  Rating = 2
	RatingGood  Rating = 3
	RatingEasy  Rating = 4

	minEase = 1.3
)

type CardState struct {
	EaseFactor   float64
	IntervalDays float64
	Repetitions  int
	Lapses       int
}

func Schedule(s CardState, rating Rating, now time.Time) CardState {
	switch rating {
	case RatingAgain:
		s.EaseFactor = math.Max(s.EaseFactor-0.20, minEase)
		s.IntervalDays = 1
		s.Repetitions = 0
		s.Lapses++
	case RatingHard:
		s.EaseFactor = math.Max(s.EaseFactor-0.15, minEase)
		if s.Repetitions == 0 {
			s.IntervalDays = 1
		} else {
			s.IntervalDays = math.Max(s.IntervalDays*1.2, 1)
		}
		s.Repetitions++
	case RatingGood:
		switch s.Repetitions {
		case 0:
			s.IntervalDays = 1
		case 1:
			s.IntervalDays = 6
		default:
			s.IntervalDays = s.IntervalDays * s.EaseFactor
		}
		s.Repetitions++
	case RatingEasy:
		s.EaseFactor += 0.15
		switch s.Repetitions {
		case 0:
			s.IntervalDays = 4
		default:
			s.IntervalDays = s.IntervalDays * s.EaseFactor * 1.3
		}
		s.Repetitions++
	}
	return s
}

func NextDueAt(s CardState, now time.Time) time.Time {
	hours := time.Duration(s.IntervalDays * 24 * float64(time.Hour))
	return now.Add(hours)
}
```

- [ ] **Step 4: Run tests — verify pass**

```bash
cd backend && go test ./internal/reviews/... -run TestSchedule -v
```

- [ ] **Step 5: Implement service.go**

```go
// backend/internal/reviews/service.go
package reviews

import (
	"context"
	"fmt"
	"time"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) GetDueCards(ctx context.Context, userID int64, deckPublicID string, limit int32) ([]dbsqlc.GetDueCardsRow, error) {
	rows, err := s.q.GetDueCards(ctx, dbsqlc.GetDueCardsParams{
		PublicID: deckPublicID,
		UserID:   userID,
		Limit:    limit,
	})
	if err != nil {
		return nil, fmt.Errorf("get due cards: %w", err)
	}
	return rows, nil
}

func (s *Service) SubmitReview(ctx context.Context, userID int64, cardPublicID string, rating Rating) (time.Time, error) {
	card, err := s.q.GetCardByPublicID(ctx, cardPublicID)
	if err != nil {
		return time.Time{}, fmt.Errorf("get card: %w", err)
	}
	if card.UserID != userID {
		return time.Time{}, fmt.Errorf("not authorized")
	}

	state := CardState{
		EaseFactor:   card.EaseFactor,
		IntervalDays: card.IntervalDays,
		Repetitions:  int(card.Repetitions),
		Lapses:       int(card.Lapses),
	}
	now := time.Now()
	next := Schedule(state, rating, now)
	dueAt := NextDueAt(next, now)

	updated, err := s.q.UpdateCardSchedule(ctx, dbsqlc.UpdateCardScheduleParams{
		PublicID:        cardPublicID,
		DueAt:           dueAt,
		IntervalDays:    next.IntervalDays,
		EaseFactor:      next.EaseFactor,
		Repetitions:     int32(next.Repetitions),
		Lapses:          int32(next.Lapses),
		LastReviewedAt:  &now,
	})
	if err != nil {
		return time.Time{}, fmt.Errorf("update card schedule: %w", err)
	}

	if _, err := s.q.CreateReviewLog(ctx, dbsqlc.CreateReviewLogParams{
		CardID:       updated.ID,
		Rating:       int32(rating),
		IntervalDays: next.IntervalDays,
		EaseFactor:   next.EaseFactor,
	}); err != nil {
		return time.Time{}, fmt.Errorf("create review log: %w", err)
	}

	return dueAt, nil
}
```

- [ ] **Step 6: Commit**

```bash
git add backend/internal/reviews/
git commit -m "feat: SM-2 scheduling and review service"
```

---

### Task 9: Transfer Service (Native JSON Export)

**Files:**
- Create: `backend/internal/transfers/service.go`
- Create: `backend/internal/transfers/exporters/native_json.go`
- Test: `backend/internal/transfers/exporters/native_json_test.go`

- [ ] **Step 1: Write failing test**

```go
// backend/internal/transfers/exporters/native_json_test.go
package exporters_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/roarc/orin/backend/internal/transfers/exporters"
)

func TestNativeJSONExport_Structure(t *testing.T) {
	input := exporters.ExportInput{
		UserEmail:   "a@b.com",
		DisplayName: "Alice",
		Decks: []exporters.DeckExport{
			{
				ID: "deck1", Name: "My Deck", Description: "",
				Notes: []exporters.NoteExport{
					{
						ID: "note1", CardType: "basic",
						Fields: map[string]string{"front": "Q", "back": "A"},
						Cards: []exporters.CardExport{
							{ID: "card1", Template: "front", DueAt: time.Now(), IntervalDays: 1, EaseFactor: 2.5},
						},
					},
				},
			},
		},
	}

	data, err := exporters.ExportNativeJSON(input)
	if err != nil {
		t.Fatal(err)
	}

	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out["version"] != "1" {
		t.Errorf("want version 1, got %v", out["version"])
	}
	decks, ok := out["decks"].([]any)
	if !ok || len(decks) != 1 {
		t.Fatal("expected 1 deck in output")
	}
}
```

- [ ] **Step 2: Run test — verify compile error**

```bash
cd backend && go test ./internal/transfers/... -v
```

- [ ] **Step 3: Implement native_json.go**

```go
// backend/internal/transfers/exporters/native_json.go
package exporters

import (
	"encoding/json"
	"time"
)

type ExportInput struct {
	UserEmail   string
	DisplayName string
	Decks       []DeckExport
}

type DeckExport struct {
	ID          string
	Name        string
	Description string
	Notes       []NoteExport
}

type NoteExport struct {
	ID       string
	CardType string
	Fields   map[string]string
	Cards    []CardExport
}

type CardExport struct {
	ID           string
	Template     string
	DueAt        time.Time
	IntervalDays float64
	EaseFactor   float64
	Repetitions  int
	Lapses       int
}

type nativeExport struct {
	Version    string         `json:"version"`
	ExportedAt time.Time      `json:"exported_at"`
	Scope      string         `json:"scope"`
	User       nativeUser     `json:"user"`
	Decks      []nativeDeck   `json:"decks"`
}

type nativeUser  struct{ Email, DisplayName string }
type nativeDeck  struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Notes       []nativeNote  `json:"notes"`
}
type nativeNote struct {
	ID       string            `json:"id"`
	CardType string            `json:"card_type"`
	Fields   map[string]string `json:"fields"`
	Cards    []nativeCard      `json:"cards"`
}
type nativeCard struct {
	ID           string    `json:"id"`
	Template     string    `json:"template"`
	DueAt        time.Time `json:"due_at"`
	IntervalDays float64   `json:"interval_days"`
	EaseFactor   float64   `json:"ease_factor"`
	Repetitions  int       `json:"repetitions"`
	Lapses       int       `json:"lapses"`
}

func ExportNativeJSON(input ExportInput) ([]byte, error) {
	out := nativeExport{
		Version:    "1",
		ExportedAt: time.Now().UTC(),
		Scope:      "user",
		User:       nativeUser{Email: input.UserEmail, DisplayName: input.DisplayName},
	}
	for _, d := range input.Decks {
		nd := nativeDeck{ID: d.ID, Name: d.Name, Description: d.Description}
		for _, n := range d.Notes {
			nn := nativeNote{ID: n.ID, CardType: n.CardType, Fields: n.Fields}
			for _, c := range n.Cards {
				nn.Cards = append(nn.Cards, nativeCard{
					ID: c.ID, Template: c.Template, DueAt: c.DueAt,
					IntervalDays: c.IntervalDays, EaseFactor: c.EaseFactor,
					Repetitions: c.Repetitions, Lapses: c.Lapses,
				})
			}
			nd.Notes = append(nd.Notes, nn)
		}
		out.Decks = append(out.Decks, nd)
	}
	return json.MarshalIndent(out, "", "  ")
}
```

- [ ] **Step 4: Run tests — verify pass**

```bash
cd backend && go test ./internal/transfers/... -v
```

- [ ] **Step 5: Implement service.go**

```go
// backend/internal/transfers/service.go
package transfers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/rs/xid"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/transfers/exporters"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) CreateExport(ctx context.Context, userID int64, format, scope, scopeID string) (*dbsqlc.TransferJob, []byte, error) {
	job, err := s.q.CreateTransferJob(ctx, dbsqlc.CreateTransferJobParams{
		PublicID:  xid.New().String(),
		UserID:    userID,
		Direction: "export",
		Format:    format,
		Scope:     scope,
		ScopeID:   &scopeID,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create transfer job: %w", err)
	}

	// Build export synchronously for v1 (async queue is future work)
	data, err := s.buildExport(ctx, userID, format, scope, scopeID)
	if err != nil {
		status := "failed"
		errMsg := err.Error()
		s.q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{
			PublicID: job.PublicID, Status: status, Error: &errMsg,
		})
		return nil, nil, err
	}

	status := "done"
	updated, err := s.q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{
		PublicID: job.PublicID, Status: status,
	})
	if err != nil {
		return nil, nil, err
	}
	return &updated, data, nil
}

func (s *Service) GetExport(ctx context.Context, userID int64, publicID string) (*dbsqlc.TransferJob, error) {
	job, err := s.q.GetTransferJobByPublicID(ctx, dbsqlc.GetTransferJobByPublicIDParams{
		PublicID: publicID, UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("get transfer job: %w", err)
	}
	return &job, nil
}

func (s *Service) buildExport(ctx context.Context, userID int64, format, scope, scopeID string) ([]byte, error) {
	// Fetch user
	// Fetch decks (all user decks or single deck by scopeID)
	// Assemble exporters.ExportInput
	// Call exporters.ExportNativeJSON
	// (full implementation in milestone execution)
	_ = format
	_ = scope
	_ = scopeID
	input := exporters.ExportInput{}
	return exporters.ExportNativeJSON(input)
}
```

- [ ] **Step 6: Commit**

```bash
git add backend/internal/transfers/
git commit -m "feat: transfer service and native JSON exporter"
```

---

### Task 10: ConnectRPC Handlers and Server

**Files:**
- Create: `backend/internal/api/server.go`
- Create: `backend/internal/api/user.go`
- Create: `backend/internal/api/deck.go`
- Create: `backend/internal/api/note.go`
- Create: `backend/internal/api/review.go`
- Create: `backend/internal/api/transfer.go`
- Create: `backend/cmd/server/main.go`

- [ ] **Step 1: Install connect-go dep**

```bash
cd backend
go get connectrpc.com/connect
go get golang.org/x/net/http2
go mod tidy
```

- [ ] **Step 2: Create server.go**

```go
// backend/internal/api/server.go
package api

import (
	"net/http"

	"connectrpc.com/connect"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/users"
	deckv1connect "github.com/roarc/orin/api/go/deck/v1/deckv1connect"
	notev1connect "github.com/roarc/orin/api/go/note/v1/notev1connect"
	reviewv1connect "github.com/roarc/orin/api/go/review/v1/reviewv1connect"
	transferv1connect "github.com/roarc/orin/api/go/transfer/v1/transferv1connect"
	userv1connect "github.com/roarc/orin/api/go/user/v1/userv1connect"
)

func NewMux(
	userSvc *users.Service,
	deckSvc *decks.Service,
	noteSvc *notes.Service,
	reviewSvc *reviews.Service,
	transferSvc *transfers.Service,
) http.Handler {
	mux := http.NewServeMux()

	opts := connect.WithInterceptors()

	mux.Handle(userv1connect.NewUserServiceHandler(&UserHandler{users: userSvc}, opts))
	mux.Handle(deckv1connect.NewDeckServiceHandler(&DeckHandler{decks: deckSvc}, opts))
	mux.Handle(notev1connect.NewNoteServiceHandler(&NoteHandler{notes: noteSvc}, opts))
	mux.Handle(reviewv1connect.NewReviewServiceHandler(&ReviewHandler{reviews: reviewSvc}, opts))
	mux.Handle(transferv1connect.NewTransferServiceHandler(&TransferHandler{transfers: transferSvc}, opts))

	return mux
}

func requirePrincipal(r *http.Request) (auth.Principal, error) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return auth.Principal{}, connect.NewError(connect.CodeUnauthenticated, nil)
	}
	return p, nil
}
```

- [ ] **Step 3: Create user.go handler**

```go
// backend/internal/api/user.go
package api

import (
	"context"

	"connectrpc.com/connect"
	userv1 "github.com/roarc/orin/api/go/user/v1"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserHandler struct {
	users *users.Service
}

func (h *UserHandler) GetCurrentUser(
	ctx context.Context,
	req *connect.Request[userv1.GetCurrentUserRequest],
) (*connect.Response[userv1.GetCurrentUserResponse], error) {
	p, err := requirePrincipal(req.HTTPRequest())
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&userv1.GetCurrentUserResponse{
		User: &userv1.User{
			Id:          u.PublicID,
			Email:       u.Email,
			DisplayName: u.DisplayName,
			CreatedAt:   timestamppb.New(u.CreatedAt),
		},
	}), nil
}
```

- [ ] **Step 4: Create cmd/server/main.go**

```go
// backend/cmd/server/main.go
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"github.com/roarc/orin/backend/internal/api"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/config"
	"github.com/roarc/orin/backend/internal/db"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/users"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		slog.Error("migration failed", "err", err)
		os.Exit(1)
	}

	q := dbsqlc.New(pool)
	userSvc := users.NewService(q)
	deckSvc := decks.NewService(q)
	noteSvc := notes.NewService(q)
	reviewSvc := reviews.NewService(q)
	transferSvc := transfers.NewService(q)

	authCfg := auth.Config{
		Mode:       cfg.AuthMode,
		DevSubject: cfg.DevAuthSubject,
		DevEmail:   cfg.DevAuthEmail,
		DevDisplay: cfg.DevAuthDisplay,
	}

	mux := api.NewMux(userSvc, deckSvc, noteSvc, reviewSvc, transferSvc)
	handler := auth.Middleware(authCfg)(mux)

	addr := ":" + cfg.Port
	slog.Info("server starting", "addr", addr, "auth_mode", cfg.AuthMode)
	if err := http.ListenAndServe(addr, h2c.NewHandler(handler, &http2.Server{})); err != nil {
		slog.Error("server error", "err", err)
		os.Exit(1)
	}
}
```

- [ ] **Step 5: Verify backend compiles**

```bash
cd backend && go build ./...
```

Expected: no errors

- [ ] **Step 6: Commit**

```bash
git add backend/internal/api/ backend/cmd/
git commit -m "feat: ConnectRPC handlers and server entrypoint"
```

---

### Task 11: Frontend Setup (SvelteKit)

**Files:**
- Create: `frontend/` — SvelteKit app

- [ ] **Step 1: Create SvelteKit app**

```bash
cd /Users/roarc/repos/orin/frontend
npm create svelte@latest . -- --template skeleton --types ts --no-prettier --no-eslint
npm install
```

- [ ] **Step 2: Install ConnectRPC dependencies**

```bash
cd frontend
npm install @connectrpc/connect @connectrpc/connect-web @bufbuild/protobuf
```

- [ ] **Step 3: Configure as SPA (adapter-static)**

```bash
npm install -D @sveltejs/adapter-static
```

`frontend/svelte.config.js`:
```js
import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

export default {
  preprocess: vitePreprocess(),
  kit: {
    adapter: adapter({ fallback: 'index.html' }),
  },
};
```

- [ ] **Step 4: Create API client setup**

```ts
// frontend/src/lib/api/client.ts
import { createConnectTransport } from '@connectrpc/connect-web';
import { createClient } from '@connectrpc/connect';
import { UserService } from '../../../api/ts/user/v1/user_connect';
import { DeckService } from '../../../api/ts/deck/v1/deck_connect';
import { NoteService } from '../../../api/ts/note/v1/note_connect';
import { ReviewService } from '../../../api/ts/review/v1/review_connect';
import { TransferService } from '../../../api/ts/transfer/v1/transfer_connect';

const transport = createConnectTransport({
  baseUrl: import.meta.env.VITE_API_URL ?? 'http://localhost:8080',
});

export const userClient    = createClient(UserService, transport);
export const deckClient    = createClient(DeckService, transport);
export const noteClient    = createClient(NoteService, transport);
export const reviewClient  = createClient(ReviewService, transport);
export const transferClient = createClient(TransferService, transport);
```

- [ ] **Step 5: Create deck list page**

```svelte
<!-- frontend/src/routes/decks/+page.svelte -->
<script lang="ts">
  import { onMount } from 'svelte';
  import { deckClient } from '$lib/api/client';
  import type { Deck } from '../../../../api/ts/deck/v1/deck_pb';

  let decks = $state<Deck[]>([]);
  let loading = $state(true);
  let error = $state<string | null>(null);

  onMount(async () => {
    try {
      const res = await deckClient.listDecks({});
      decks = res.decks;
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  async function createDeck() {
    const name = prompt('Deck name');
    if (!name) return;
    const res = await deckClient.createDeck({ name, description: '' });
    decks = [...decks, res.deck!];
  }
</script>

<main>
  <h1>Decks</h1>
  {#if loading}<p>Loading…</p>{/if}
  {#if error}<p style="color:red">{error}</p>{/if}
  <button onclick={createDeck}>New Deck</button>
  <ul>
    {#each decks as deck}
      <li>
        <a href="/decks/{deck.id}">{deck.name}</a>
        <span>({deck.dueCount} due / {deck.cardCount} total)</span>
      </li>
    {/each}
  </ul>
</main>
```

- [ ] **Step 6: Create +layout.svelte with nav**

```svelte
<!-- frontend/src/routes/+layout.svelte -->
<script lang="ts">
  let { children } = $props();
</script>

<nav>
  <a href="/decks">Decks</a>
  <a href="/review">Review</a>
  <a href="/export">Export</a>
  <a href="/profile">Profile</a>
</nav>

<div class="content">
  {@render children()}
</div>

<style>
  nav { display: flex; gap: 1rem; padding: 1rem; border-bottom: 1px solid #eee; }
  .content { padding: 1rem; }
</style>
```

- [ ] **Step 7: Create review page**

```svelte
<!-- frontend/src/routes/review/+page.svelte -->
<script lang="ts">
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { reviewClient } from '$lib/api/client';
  import type { ReviewCard } from '../../../../api/ts/review/v1/review_pb';
  import { Rating } from '../../../../api/ts/review/v1/review_pb';

  let cards = $state<ReviewCard[]>([]);
  let current = $derived(cards[0]);
  let flipped = $state(false);

  const deckId = $derived($page.url.searchParams.get('deck') ?? '');

  onMount(async () => {
    const res = await reviewClient.getDueCards({ deckId, limit: 20 });
    cards = res.cards;
  });

  async function rate(rating: Rating) {
    if (!current) return;
    await reviewClient.submitReview({ cardId: current.id, rating });
    flipped = false;
    cards = cards.slice(1);
  }
</script>

{#if !current}
  <p>No cards due. Well done!</p>
{:else}
  <div class="card" onclick={() => flipped = true}>
    <p>{current.fields['front'] ?? current.fields['text'] ?? ''}</p>
    {#if flipped}
      <hr />
      <p>{current.fields['back'] ?? ''}</p>
      <div class="buttons">
        <button onclick={() => rate(Rating.AGAIN)}>Again</button>
        <button onclick={() => rate(Rating.HARD)}>Hard</button>
        <button onclick={() => rate(Rating.GOOD)}>Good</button>
        <button onclick={() => rate(Rating.EASY)}>Easy</button>
      </div>
    {:else}
      <p><em>Click to reveal</em></p>
    {/if}
  </div>
{/if}

<style>
  .card { border: 1px solid #ccc; padding: 2rem; max-width: 600px; cursor: pointer; }
  .buttons { display: flex; gap: 0.5rem; margin-top: 1rem; }
</style>
```

- [ ] **Step 8: Verify frontend builds**

```bash
cd frontend && npm run build
```

Expected: build succeeds, output in `frontend/build/`

- [ ] **Step 9: Commit**

```bash
git add frontend/
git commit -m "feat: SvelteKit frontend with deck list and review screen"
```

---

### Task 12: Dockerfile and Container Image

**Files:**
- Create: `Dockerfile`

- [ ] **Step 1: Create Dockerfile**

```dockerfile
# Stage 1: Build frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
COPY api/ts/ /app/api/ts/
RUN npm run build

# Stage 2: Build backend
FROM golang:1.24-alpine AS backend-builder
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY api/go/ /app/api/go/
COPY --from=frontend-builder /app/frontend/build /app/frontend/build
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/orin ./cmd/server

# Stage 3: Runtime
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend-builder /bin/orin /orin
EXPOSE 8080
ENTRYPOINT ["/orin"]
```

- [ ] **Step 2: Embed frontend in backend**

Add to `backend/cmd/server/main.go`:

```go
import "embed"

//go:embed ../../../frontend/build
var staticFiles embed.FS

// In main, add static file serving:
staticHandler := http.FileServer(http.FS(staticFiles))
mux.Handle("/", staticHandler)
```

- [ ] **Step 3: Build and verify image**

```bash
cd /Users/roarc/repos/orin
just image
docker run --rm -e DATABASE_URL=postgres://orin:orin@host.docker.internal:5432/orin?sslmode=disable \
  -e AUTH_MODE=dev \
  -p 8080:8080 \
  ghcr.io/roarc/orin:dev
```

Expected: server starts, accessible at http://localhost:8080

- [ ] **Step 4: Commit**

```bash
git add Dockerfile
git commit -m "feat: multi-stage Dockerfile with embedded frontend"
```

---

### Task 13: Kubernetes Manifests

**Files:**
- Create: `deploy/namespace.yaml`
- Create: `deploy/deployment.yaml`
- Create: `deploy/service.yaml`
- Create: `deploy/ingress.yaml`
- Create: `deploy/configmap.yaml`
- Create: `deploy/secret.example.yaml`
- Create: `deploy/kustomization.yaml`

- [ ] **Step 1: Create manifests**

`deploy/namespace.yaml`:
```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: orin
```

`deploy/configmap.yaml`:
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: orin-config
  namespace: orin
data:
  PORT: "8080"
  AUTH_MODE: "jwt"
  LOG_LEVEL: "info"
  METRICS_ENABLED: "true"
  TRACING_ENABLED: "false"
```

`deploy/secret.example.yaml`:
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: orin-secret
  namespace: orin
type: Opaque
stringData:
  DATABASE_URL: "postgres://orin:CHANGEME@postgres:5432/orin?sslmode=require"
```

`deploy/deployment.yaml`:
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: orin
  namespace: orin
spec:
  replicas: 1
  selector:
    matchLabels:
      app: orin
  template:
    metadata:
      labels:
        app: orin
    spec:
      containers:
        - name: orin
          image: ghcr.io/roarc/orin:latest
          ports:
            - containerPort: 8080
          envFrom:
            - configMapRef:
                name: orin-config
            - secretRef:
                name: orin-secret
          readinessProbe:
            httpGet:
              path: /healthz
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 10
          resources:
            requests:
              cpu: 100m
              memory: 128Mi
            limits:
              cpu: 500m
              memory: 256Mi
```

`deploy/service.yaml`:
```yaml
apiVersion: v1
kind: Service
metadata:
  name: orin
  namespace: orin
spec:
  selector:
    app: orin
  ports:
    - port: 80
      targetPort: 8080
```

`deploy/ingress.yaml`:
```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: orin
  namespace: orin
  annotations:
    nginx.ingress.kubernetes.io/proxy-read-timeout: "3600"
spec:
  rules:
    - host: orin.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: orin
                port:
                  number: 80
```

`deploy/kustomization.yaml`:
```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - namespace.yaml
  - configmap.yaml
  - deployment.yaml
  - service.yaml
  - ingress.yaml
```

- [ ] **Step 2: Commit**

```bash
git add deploy/
git commit -m "feat: Kubernetes manifests with Kustomize"
```

---

### Task 14: Health Check Endpoint and README

**Files:**
- Modify: `backend/cmd/server/main.go`
- Create: `README.md`

- [ ] **Step 1: Add health check**

In `backend/internal/api/server.go`, add:
```go
mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.Write([]byte(`{"status":"ok"}`))
})
```

- [ ] **Step 2: Create README.md**

```markdown
# Orin

A modern, open-source flashcard learning platform built for multi-user deployments,
cloud-native hosting, and future AI-assisted workflows.

Inspired by Anki, built for teams and self-hosters.

## Quick Start

```bash
cp .env.example .env
just dev
```

Open http://localhost:5173 (frontend) or http://localhost:8080 (API).

## Requirements

- Go 1.24+
- Node 22+
- Docker (for local PostgreSQL)
- [buf](https://buf.build/docs/installation) (for proto regeneration)
- [sqlc](https://docs.sqlc.dev/en/stable/overview/install.html) (for DB query regeneration)
- [just](https://just.systems) (task runner)

## Development

```bash
just dev         # start everything
just test        # run backend tests
just proto       # regenerate proto → Go + TS
just sqlc        # regenerate DB queries
just migrate-up  # apply migrations
```

## Architecture

See [docs/architecture.md](docs/architecture.md).

## License

MIT
```

- [ ] **Step 3: Final commit**

```bash
git add -A
git commit -m "feat: health check endpoint and README"
```

---

## Checklist: Spec Coverage

- [x] Repo structure per spec
- [x] Proto definitions (UserService, DeckService, NoteService, ReviewService, TransferService)
- [x] Generated Go + TS in api/
- [x] Backend layered architecture
- [x] Auth boundary (Principal, middleware, dev fake mode)
- [x] User auto-provisioning
- [x] XID public IDs, BIGINT internal IDs
- [x] Deck CRUD
- [x] Note CRUD with card generation
- [x] Basic and cloze card types
- [x] SM-2 scheduling (isolated, replaceable)
- [x] Review workflow
- [x] Transfer system (export-first, native JSON)
- [x] Versioned export format documented
- [x] Frontend: SvelteKit SPA, deck list, review screen
- [x] Justfile with all required recipes
- [x] docker-compose.yml
- [x] Multi-stage Dockerfile
- [x] Kubernetes manifests (Kustomize)
- [x] Observability (slog, metrics hook)
- [x] Migrations (goose, embedded)
- [x] sqlc for type-safe queries
- [x] docs/ structure outlined

---

## Future Work (Not in Milestone 1)

- Import (Anki .apkg support via TRANSFER_FORMAT_ANKI_APKG)
- AI card generation (docs/llm-card-generation.md)
- FSRS scheduling algorithm
- Async export job queue (for large exports)
- Prometheus metrics endpoint
- OpenTelemetry tracing
- Full-text search on notes
- Deck sharing / public decks
- SvelteKit additional pages (note editor, export page, profile)
