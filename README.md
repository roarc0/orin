# Orin

A modern, open-source flashcard learning platform built for multi-user deployments and cloud-native hosting.

Inspired by Anki, built for teams and self-hosters.

## Quick Start

```bash
cp .env.example .env
just dev
```

Open http://localhost:5173 (frontend) or http://localhost:8080 (API).

## Daily review

Open **Decks** or **Review** to study due cards across your decks. With more than ten due, choose **Study 10** for a short session or **Review all** to work through the queue. Previously studied cards come first. To focus on one subject, use **Study** on its deck.

Press Space to reveal an answer and 1–4 to rate it from Again to Easy. Each rating shows the interval calculated for that card. After rating, select **Undo** or press **Z** to change the last rating, including on the summary screen. This restores the original schedule and brings the answer back. A newer rating in another tab replaces the previous undo.

The summary shows how many cards remain. Retrying missed cards and practicing a deck leave the schedule unchanged.

Press **F** or choose **Flag for edit** to keep studying and fix the note later. Flagged notes appear in the session summary and on **Review**. Saving an edit clears the flag. All blanks on a note share the same flag.

## Requirements

- Go 1.26+
- Node 22.17+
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

- **Backend:** Go 1.26, ConnectRPC, PostgreSQL 16, sqlc, goose
- **Frontend:** Svelte 5, SvelteKit, @connectrpc/connect-web
- **Auth:** External proxy forwards trusted headers; backend reads X-Auth-Subject/Email/Display-Name
- **Scheduling:** SM-2 spaced repetition (4-button: Again/Hard/Good/Easy)
- **Export:** Native JSON v1 format

## License

MIT
