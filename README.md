# Orin

A modern, open-source flashcard learning platform built for multi-user deployments and cloud-native hosting.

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
- [buf](https://buf.build/docs/installation) (proto regeneration)
- [sqlc](https://docs.sqlc.dev/en/stable/overview/install.html) (DB query regeneration)
- [just](https://just.systems) (task runner)

## Development

```bash
just dev         # start everything (see Justfile for details)
just test        # run backend tests
just proto       # regenerate proto → Go + TypeScript
just sqlc        # regenerate DB queries
just migrate-up  # apply migrations
just image       # build Docker image
```

## Architecture

- **Backend:** Go 1.24, ConnectRPC, PostgreSQL 16, sqlc, goose
- **Frontend:** Svelte 5, SvelteKit, @connectrpc/connect-web
- **Auth:** External proxy forwards trusted headers; backend reads X-Auth-Subject/Email/Display-Name
- **Scheduling:** SM-2 spaced repetition (4-button: Again/Hard/Good/Easy)
- **Export:** Native JSON v1 format

## License

MIT
