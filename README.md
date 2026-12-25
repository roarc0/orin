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

## Deck builder

Open **Agent** and enter a topic or choose **Documents**. You can paste notes and add text-based PDFs, TXT, Markdown or CSV files. Each job accepts up to eight sources, 20 MB per file and 240,000 extracted characters in total. Scans need OCR first. Choose a target of 5–40 cards and give any language or level instructions.

The browser extracts text locally. Orin sends the extracted text to the configured model in sections, saves summaries and writes cards in batches. **Include web search** sends only the topic to English Wikipedia, or to Google via Serper if you set `ORIN_SERPER_API_KEY`. It uses search snippets and links. Review the sources and answers before creating a deck.

The server saves each completed step in PostgreSQL. Reopen a job from **Decks** or **Agent → History**. After a server restart, the interrupted step can resume after its 30-second lease expires. Cancelled and failed jobs keep their progress for manual retry. Changing the model or endpoint pauses existing work until you restore the original settings and retry.

Draft edits and selections survive a reload in the same tab. Publishing creates the selected cards together and clears the job's working data. Source labels and links remain in the note fields. Deleting a job removes its saved material and leaves published decks intact.

### Model setup

Orin checks `http://127.0.0.1:7342/v1/models` for `gemma-4-12b-it` by default. If Squirrel already runs that model, open **Agent** and look for **Online**. Both apps can use the same endpoint. Requests may queue while the other app is generating.

For independent startup, install `llama-server` on your PATH and set `ORIN_AI_MODEL_FILE` in the root `.env` to an existing GGUF. For the default model, Orin also checks for `gemma-4-12B-it-qat-UD-Q4_K_XL.gguf` in `~/.local/share/orin/models` and the sibling Squirrel checkout's `data/models`. Restart `just dev` after configuration changes. **Start local model** appears for an available loopback port with no configured credentials. Orin leaves the process running when it exits. When Orin starts the model first, point Squirrel at the shared endpoint and disable its own auto-start.

For another OpenAI-compatible provider, set `ORIN_AI_URL` (base URL including the API version) and `ORIN_AI_MODEL` (exact model ID). The provider must support `GET /models` and `POST /chat/completions` with JSON object output. Use HTTPS outside loopback. Set `ORIN_AI_KEY` for bearer authentication or `ORIN_AI_USERNAME` and `ORIN_AI_PASSWORD` for Basic authentication. Keep credentials server-side. A remote model receives the material you submit.

Development Agent requests require a loopback connection. For hosted use, run behind a trusted authenticating proxy that strips incoming identity headers and sets the verified user's headers. Model startup is disabled outside development.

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
