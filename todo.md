# Orin roadmap

Done so far: one-click study from each deck, the daily **Study 10** session, practice mode that leaves schedules alone, flagging notes during review, scheduler interval previews, undo of the latest rating, and the 355 repaired Anki due dates. The [product audit](docs/product-improvements.md) has the reasoning behind these.

Squirrel paths below are relative to `~/repos/squirrel`.

## Next up

1. **Trustworthy backup and restore.** This has to work before any migration touches real data.
2. **Account isolation.** Extend two-user tests to every transfer and review operation.
3. **Two tabs, ⌘K and toasts.** Small, layout-only changes that simplify navigation and give every action the same feedback.
4. **Agent approval inbox.** Highlight near-duplicates and pending changes from the deck list.

## Deck library

- [x] **Color, icon, rename and export from the list.** The ⋮ menu on each deck card offers **Rename and style**, **Export for Anki** and **Export Orin backup**. Colors are daisyUI theme tokens and icons come from a server-checked Lucide allowlist. Both survive native JSON round trips, and renames that leave them unset keep the current style.
- [ ] **Organize.** Add duplicate (notes only, with a fresh schedule), archive (hidden from the list and from due counts) and pin to top. Add sorting by due count, name or last studied, plus a name filter. Keep the sort and filter in the URL.
- [ ] **Topic tags.** Create, rename, color and delete tags per account, such as *Languages* or *Work*. A deck can have several. Select multiple decks on the list and apply or remove tags in one step. Group the deck list by tag, with collapsible sections and an *Untagged* group, or show it flat. Filter to one or more topics, or hide some, and remember the choice per account; due counts and **Study 10** follow the visible decks, so studying one topic is one tap. Store tags in a `deck_tags` join table owned by the user, include them in native JSON round trips, and expose them in ⌘K.
- [ ] **Undo instead of confirm.** Delete and archive happen at once and show an **Undo** toast for 10 seconds. Back this with a soft delete that is purged later, so a misclick never loses a deck.

## Import, export and backup

- [ ] **Back up and restore the library.** Add both actions to the menu in the deck list header, using `TRANSFER_SCOPE_USER` with native JSON. Reopen each archive to verify it. Before writing anything, restore shows deck, note, card and review counts. It always creates new decks and never overwrites. Commit the import as a single unit, so a failed run leaves no partial decks. Use Squirrel's README recovery procedure as the model for verification.
- [ ] **Lossless round trip.** Version the native format so it includes review logs and the last review time. Accept `.json` in the file picker, and reject unsupported versions before writing. Export cloze notes to `.apkg` as real cloze notes, and warn before any export that would lose content.
- [ ] **Richer Anki imports.** Preview deck names, sample prompts, duplicates and unsupported fields before writing. Keep safe formatting, images and audio. Show transfer history and progress.
- [ ] **Scheduled backups.** Run a nightly `pg_dump` with retention (7 daily, 4 weekly), plus a monthly restore drill into a throwaway database that compares row counts. Show the last successful backup in the UI.
- [ ] **Safe uploads.** Cap upload size, guard `.apkg` extraction against zip bombs and path traversal, and stream large files instead of buffering them in memory.
- [ ] **Paste a batch.** Paste tab-separated question and answer pairs. Preview them, highlight duplicates, save valid rows in one operation and keep bad rows for fixing.

## Accounts (Google)

- [x] **Sign-in.** Follow Squirrel’s sign-in flow using Google’s stable subject ID, state and PKCE. Use revocable PostgreSQL sessions and HTTP-only cookies. Test expiry, sign-out and stale tabs.
- [x] **Claim existing data.** The operator can move a local library to an empty Google account with `just claim-google`. Test successful transfer and rollback on conflict using a disposable database.
- [x] **Switch accounts.** Show the active identity and synchronize account changes across tabs. Save each account’s theme, preset or custom primary and secondary colors. Block stale writes and clear local draft edits when the owner changes.
- [x] **Activation.** Verify Google login, rehearse a restore and ownership transfer on a copy, then compare counts after the transfer.
- [ ] **Isolation.** Filter by owner on the server. Test two users against every read and write, including import, export, undo, jobs and publishing. Only operators can start the model or change credentials.
- [ ] **Privacy and limits.** Add per-user queue budgets, job retention, and account export and deletion, with cascade tests. Users share inference capacity and nothing else.

## Agent deck builder

- [x] **Model.** Verify Gemma 4 on the shared OpenAI-compatible endpoint, display status and offer local GGUF startup when the port is free. Orin leaves Squirrel’s server running. See Squirrel’s `backend/internal/localai`.
- [x] **Sources.** Accept topics, pasted notes, PDFs and text files. Opt-in search sends only the topic to Wikipedia or Google via Serper. Show the provider before submission. The model has no write tools. See Squirrel’s `backend/internal/service/topic_service.go` and `backend/internal/mcp`.
- [x] **Generation.** Summarize sections, draft cards in batches, filter duplicate questions and associate each sourced card with a summary or search snippet.
- [x] **Durable jobs.** Save each section and batch in PostgreSQL under the owner. Reopen jobs from history, the dashboard or a URL. Support cancellation, resume and deletion. Verified recovery after a backend restart. See Squirrel’s `backend/internal/service/continuous_refresh.go`.
- [x] **New decks.** Review, edit and select cards before creating a deck in one transaction. Test double submission and cross-account access.
- [ ] **Draft sync.** Save manual edits and selections across devices. Today generated drafts live on the server and manual changes stay in the current tab.
- [x] **Requests and revisions.** Use a single request to plan the size and topic. Reuse saved documents and summaries. Review the conversation beside proposed additions or edits to an existing deck. Keep the original schedule and reject stale edits.
- [ ] **Approve proposed entries.** Agent output is only ever a proposal. Proposals for a new deck, or for additions to an existing one, wait in a **To review** inbox with a badge on the deck. Each entry shows the card preview, its source excerpt and any near-duplicate already in the deck. Approve, edit and approve, or reject one entry at a time, or approve all at once. Shortcuts: A approves, R rejects, E edits. Approved entries are written in one transaction and enter the schedule as new cards. Rejections, with an optional reason, feed into the next generation run. Nothing reaches the library without approval. Test double approval and cross-account access.
- [ ] **Explain this card.** During review, ask the model about the current card only, without history or other decks. After a miss, offer a rewrite, which goes through the same approval as other proposals. This pairs with leech rescue.
- [ ] **Measure.** Run a representative textbook and track coverage, unsupported answers, time per section and retries. Never log source text.
- [ ] **Later.** OCR, office documents, excerpt citations, cloze drafts, difficulty control and regeneration of weak cards.

## Study

- [ ] **Fast rating.** On the keyboard, Space reveals, 1–4 rates, U undoes and E edits, with a `?` overlay listing the keys. Disable shortcuts while an editor has focus. On phones, tap to reveal and swipe left for **Again** and right for **Good**, with large rating buttons within thumb reach.
- [ ] **New-card limits.** Set a daily limit of new cards per deck, so a large import does not flood one day. Show remaining new cards next to due cards.
- [ ] **Stats and forecast.** Show daily reviews, streaks, a retention heatmap and a seven-day due forecast, with per-deck summaries. Respect time zone boundaries, exclude practice and undone ratings, and distinguish missing history from zero activity.
- [ ] **Leech rescue.** List cards with repeated lapses, and offer to split, rewrite (optionally with the agent) or pause each one.
- [ ] **Card browser and quick search.** Search both sides and filter by type, due date, interval, ease and lapses, with reversible bulk actions and server-side pagination. Add ⌘K quick search across decks, notes and jobs, as in Squirrel's `ui/src/components/QuickSearchModal.tsx`.
- [ ] **Templates.** Support note types beyond basic and cloze, and keep imported fields intact on edit and export.
- [ ] **Later.** Offline installable study with idempotent sync, and an opt-in FSRS simulation with a rollback path.

## Experience polish

- [ ] **Two tabs and a command palette.** Reduce the primary nav to **Decks · Agent**. Review repeats the Decks hero (Study 10, Review all), so studying starts from there and from deck cards. Move library backup, restore and import into the account menu; per-deck export already lives in the ⋮ menu. Add ⌘K to jump to a deck, study it, create a deck, start an agent job, search notes and switch theme or account. Keep `/review` and `/transfer` URLs working.
- [ ] **Toasts.** One shared store for saved, exported, failed and **Undo** messages, announced to screen readers. Replace the `alert()` in `EditableText`. This backs the undo and optimistic-edit items below.
- [ ] **Optimistic edits.** Renames, flags and ratings update immediately and roll back with a toast if the save fails.
- [ ] **Note drawer.** On a deck page, open a note in a right-side drawer instead of editing inline, keeping the list and scroll position. Up and down arrows step through notes; on phones it becomes a full-screen sheet. The card browser and leech rescue reuse it.
- [ ] **Activity tray.** Turn the pulsing Agent dot into a popover with running jobs and progress, drafts ready to review and, later, the approval inbox count.
- [ ] **Study screen.** A thin progress bar for cards left, and an end-of-session summary (reviewed, missed, still due) with **Retry missed** and **Study 10 more**.
- [ ] **Phone bar.** **Decks · Study · Agent · Me**, with Study as a larger centered button that starts the daily session in one tap. Me holds account, theme, backup and import.
- [ ] **Consistent states.** Use the same skeleton, empty state and retry-on-error pattern on every page, never a blank screen or a silent zero.
- [ ] **Pick up where you left off.** Reopening the app resumes an unfinished session, with the same card and the remaining queue.
- [ ] **Accessible by default.** Visible focus rings, labeled icon buttons and reduced motion when the OS asks for it. Check contrast for every theme.

## Engineering

- [ ] **Single verification command.** One `just verify` that runs tests against a disposable seeded database, a fake model provider, phone and dark-mode screenshots, and a bundle budget. Reference: Squirrel's `justfile` and UI smoke tests.
- [ ] **Feature map.** Document which UI, RPC, storage and tests own each feature, as in Squirrel's `AGENTS.md`. Lazy-load heavy views.
- [ ] **Useful telemetry.** Build on the existing OpenTelemetry setup with a small dashboard of RPC latency and errors, import and export durations, and job queue depth. Alert when the nightly backup fails. Never include note text in spans.
- [ ] **CI for core flows.** Run the first-card, cloze, queue and transfer checks on PostgreSQL. Smoke-test the packaged app, including a direct refresh on a deck URL.
