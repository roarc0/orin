# Orin roadmap

Done so far: one-click study from each deck, the daily **Study 10** session, practice mode that leaves schedules alone, flagging notes during review, scheduler interval previews, undo of the latest rating, and the 355 repaired Anki due dates. The [product audit](docs/product-improvements.md) has the reasoning behind these.

Squirrel paths below are relative to `~/repos/squirrel`.

## Next up

1. **Account isolation.** Extend two-user tests to every transfer and review operation.
2. **Anki compatibility.** Test structured packages in Anki desktop, including field order, reverse cards, TTS and missing voices.
3. **Large imports.** Stream packages and keep progress, cancellation and past results visible.

## Deck library

- [x] **Color, icon, rename and export from the list.** The ⋮ menu on each deck card offers **Rename and style**, **Export for Anki** and **Export Orin backup**. Colors are daisyUI theme tokens and icons come from a server-checked Lucide allowlist. Both survive native JSON round trips, and renames that leave them unset keep the current style.
- [x] **Organize.** Pin, archive, duplicate with fresh schedules, search and sort by name, last studied or due count. Switch between a grid and a compact list. A mature card has reached an interval of at least 21 days.
- [x] **Topic groups.** Assign comma-separated topics in the deck editor. Filter by topic and collapse groups. Native backups preserve topics, pins, archive state and limits.
- [x] **Topic management.** Assign topics in bulk, rename and color them, save account filters and study across selected topics.
- [x] **Undo instead of confirm.** Share a ten-second Undo notice for deck archive, deck trash and note trash. Restore later from Trash with scheduling history intact.

## Import, export and backup

- [x] **Back up and restore the library.** The deck list menu and Transfer page offer verified JSON downloads and a restore preview with names and counts. Restores create new decks in one transaction. Tested recovery, name collisions, account boundaries and rollback on a failed review insert.
- [x] **Native JSON v2.** Preserve flags, active and retired cards, schedules, last review times and review logs. Accept v1 with a warning and reject unsupported versions before writing.
- [x] **Anki export fidelity.** Write basic and cloze models with one card per distinct deletion number. Round-trip bold, italics, restricted color spans, lists, tables, inline math and raster images. Test exports in Anki's importer.
- [x] **Anki transfer preview.** Show deck counts and compatibility limits for fields, templates, media, speech and scheduling before download. Offer a native backup.
- [x] **Richer Anki imports.** Preview names, samples, duplicates and conversion warnings. Merge into a deck or create separate decks. Read legacy and compressed media manifests and round-trip supported images and audio.
- [ ] **Transfer history.** Show progress and past results.
- [x] **Scheduled backups.** Verify each daily server backup by restoring and counting rows. Keep seven daily and four weekly snapshots and display the verification time in Transfer.
- [x] **Upload limits.** Bound transfer requests, Anki collection extraction and expanded media. Reject unsafe paths, symlinks and duplicate ZIP members.
- [ ] **Streaming imports.** Replace buffered transfer messages for large packages.
- [x] **Paste a batch.** Paste tab-separated question and answer pairs. Preview them, highlight duplicates, save valid rows in one operation and keep bad rows for fixing.

## Accounts (Google)

- [x] **Sign-in.** Follow Squirrel’s sign-in flow using Google’s stable subject ID, state and PKCE. Use revocable PostgreSQL sessions and HTTP-only cookies. Test expiry, sign-out and stale tabs.
- [x] **Claim existing data.** The operator can move a local library to an empty Google account with `just claim-google`. Test successful transfer and rollback on conflict using a disposable database.
- [x] **Switch accounts.** Show the active identity and synchronize account changes across tabs. Save each account’s theme, preset or custom primary and secondary colors. Block stale writes and clear local draft edits when the owner changes.
- [x] **Activation.** Verify Google login, rehearse a restore and ownership transfer on a copy, then compare counts after the transfer.
- [ ] **Isolation.** Filter by owner on the server. Test two users against every read and write, including import, export, undo, jobs and publishing. Only operators can start the model or change credentials.
- [x] **Queue budget.** Limit generation to three active jobs per account, including retries and plan approvals.
- [x] **Privacy and limits.** Offer 30- or 90-day job retention, account JSON downloads and confirmed Google account deletion. Test deletion cascades and check the operator ID for model startup outside development.

## Agent deck builder

- [x] **Card quality checks.** Hold potential answer leaks, ambiguity and overly long prompts for review. Preview an AI correction before applying it.
- [x] **Document reader.** Browse saved pages beside summaries, reopen local PDFs, highlight text, ask questions and attach excerpts.

- [x] **Model.** Verify Gemma 4 on the shared OpenAI-compatible endpoint, display status and offer local GGUF startup when the port is free. Orin leaves Squirrel’s server running. See Squirrel’s `backend/internal/localai`.
- [x] **Sources.** Accept topics, pasted notes, PDFs and text files. Opt-in search sends only the topic to Wikipedia or Google via Serper. Show the provider before submission. The model has no write tools. See Squirrel’s `backend/internal/service/topic_service.go` and `backend/internal/mcp`.
- [x] **Generation.** Summarize sections, draft cards in batches, filter duplicate questions and associate each sourced card with a summary or search snippet.
- [x] **Durable jobs.** Save each section and batch in PostgreSQL under the owner. Reopen jobs from history, the dashboard or a URL. Support cancellation, resume and deletion. Verified recovery after a backend restart. See Squirrel’s `backend/internal/service/continuous_refresh.go`.
- [x] **New decks.** Review, edit and select cards before creating a deck in one transaction. Test double submission and cross-account access.
- [x] **Agent workspace.** Search requests and replies, filter active jobs and pending approvals, reuse documents and summaries, and review live proposals beside the conversation. Follow-ups keep earlier turns.
- [x] **Tutor handoff.** Open a saved Agent conversation with the selected card and optional recent discussion. Review proposals without leaving study.
- [x] **Deck maintenance.** Highlight repeated misses, practice weak cards, compare and merge repeated basic questions with undo, and preview Agent corrections side by side.
- [x] **Local model evaluation.** Run document and translation exercises with `just evaluate`. See [results and limits](docs/agent-evaluation.md).
- [x] **Deck audit.** Inspect each batch for ambiguity, answer leaks, repeated prompts, gaps and uncertain facts. Show reasons and allow individual or bulk review.
- [x] **Full Agent mode.** Choose Plan first, edit the outline and search query, combine sources, restrict edits and approve proposals as they arrive.
- [x] **Draft sync.** Save a new request’s text, unsent follow-ups, rejection feedback, deck details and edited proposals per account. Keep uploaded files local until submission.
- [x] **Requests and revisions.** Use a single request to plan the size and topic. Reuse saved documents and summaries. Review the conversation beside proposed additions or edits to an existing deck. Keep the original schedule and reject stale edits. Carry approved note IDs through follow-ups, propose deck descriptions and check normalized fronts across the deck.
- [x] **Live review.** Preview complete cards as they arrive. Edit, approve or reject individually or in bulk. Save each approval immediately and reverse the addition or edit on rejection. Bulk changes are atomic. New arrivals start pending. Test partial responses, cancellation, double approval and account isolation.
- [x] **Approval inbox.** Review pending drafts from the library or a deck badge. Compare similar fronts and source summaries, use keyboard shortcuts and send rejection feedback with a revision. Bulk approval skips potential duplicates and both bulk actions preserve prior decisions.
- [x] **Language practice.** Keep translations, pronunciation and examples on the back. Separate model examples into front and back fields and split arrow pairs before duplicate checks.
- [x] **Explain this card.** Ask about a revealed card or the last miss. Get examples, mnemonics and explanations. Review proposed rewrites, splits and related cards in place or through the Agent inbox.
- [ ] **Measure.** Run a representative textbook and track coverage, unsupported answers, time per section and retries. Never log source text.
- [x] **Grounded drafts.** Show document passages, PDF page ranges and web snippets behind revealed answers. Offer Anki cloze drafts and difficulty levels.
- [x] **Study materials.** Extract DOCX and PPTX text, recognize English scans and images locally, and highlight a sentence in the document reader.
- [x] **Agent improvements.** Draft into template fields, suggest an individual field and propose rewrites for repeatedly missed cards.

## Study

- [x] **Exam plan.** Pace one deck toward a target date with due reviews first, a daily new-card allowance and a warning about restrictive limits.
- [x] **Image occlusion.** Draw boxes and generate Anki-compatible image cards with optional answer labels.
- [x] **Playback.** Choose the voice using the prompt’s script and first line. Keep local voice choices separate across scripts.

- [x] **Fast rating.** On the keyboard, Space reveals, 1–4 rates, U undoes and E edits, with a `?` overlay listing the keys. Disable shortcuts while an editor has focus. Add tap-to-reveal alongside mobile swipes.
- [x] **New-card limits.** Set a daily limit of new cards per deck, so a large import does not flood one day. Show remaining new cards next to due cards.
- [x] **Stats and forecast.** Study activity, streaks, 30-day recall and a seven-day forecast by deck, with drill-down to difficult notes. Local days exclude practice and undone ratings.
- [x] **Coach picks.** Recommend practice across decks and topics using recent scheduled ratings.
- [x] **Leech rescue.** List cards with repeated lapses, and offer to split, rewrite (optionally with the agent) or pause each one.
- [x] **Card browser and quick search.** Use ⌘K to search both sides, decks and jobs. Filter by schedule, type, status or repeated fronts. Edit in a drawer and undo bulk moves, replacements, flags, suspension and trash.
- [x] **Review layout.** Keep all four ratings visible after reveal and dock the tutor beside a card on desktop.
- [x] **Pronunciation.** Switch voices between phrases, remember each language, compare a short local recording and optionally connect a local neural speech service.
- [x] **Study tools.** Standard review, reverse sides, listening, typing and local read-aloud with per-deck voice overrides. Keep the same underlying notes. Display formatting and tutor edits during review.
- [x] **Templates.** Design and reuse structured notes, preview field styling and speech languages, schedule forward, reverse and listening cards independently, and preserve supported custom fields through Anki import, edit and export.
- [x] **Custom sessions.** Set a goal, limit by count or time, choose a topic and practice weak or recently missed cards.
- [x] **Scheduling.** Opt in to FSRS, compare projected returns at a chosen retention, or switch back to Classic without rewriting due dates.
- [x] **Offline review.** Installable app, encrypted card downloads, stale-rating checks on reconnect, four ratings and mobile swipes.
- [x] **Visual editor.** Format, add images, tables, lists and formulas, and preview both sides before saving.

## Experience polish

- [x] **Command palette.** Jump to decks and study sessions, search cards, create decks, start audits and reach account settings. Transfer lives in the account menu.
- [ ] **Two tabs.** Evaluate whether Decks and Agent alone work better than the current direct Review and Stats links.
- [x] **Toasts.** Share feedback for saves, exports and failures. Deck and note actions retain Undo, and failed inline edits keep drafts.
- [x] **Optimistic edits.** Update inline renames, flags and scheduled ratings immediately with rollback on failure. Wait for confirmation on the last card and in custom sessions.
- [x] **Reuse the browser editor.** Bring the card browser’s drawer to deck pages, including support for changing cloze numbers and navigating flagged notes.
- [x] **Activity tray.** Show running jobs, progress and pending approvals in the header.
- [x] **Study screen.** A thin progress bar for cards left, and an end-of-session summary (reviewed, missed, still due) with **Retry missed** and **Study 10 more**.
- [x] **Mobile study.** Start Study 10 directly from the phone bar. Account, theme and transfer are in the header menu.
- [ ] **Consistent states.** Use the same skeleton, empty state and retry-on-error pattern on every page, never a blank screen or a silent zero.
- [x] **Daily dashboard.** Show a daily ring, study time estimate, queue breakdown and streak. Resume a session using saved card IDs and fresh contents.
- [x] **Cross-device resume.** Sync session progress, missed-card retries, unsent typed answers and last-rating undo across devices.
- [ ] **Accessible by default.** Visible focus rings, labeled icon buttons and reduced motion when the OS asks for it. Check contrast for every theme.

## Engineering

- [x] **Single verification command.** Run backend tests with disposable PostgreSQL and a simulated provider, vet, frontend checks, tests and a production build via `just verify`.
- [ ] **Browser regression checks.** Automate phone and dark-mode screenshots and track the bundle budget.
- [ ] **Feature map.** Document which UI, RPC, storage and tests own each feature, as in Squirrel's `AGENTS.md`. Lazy-load heavy views.
- [ ] **Useful telemetry.** Build on the existing OpenTelemetry setup with a small dashboard of RPC latency and errors, import and export durations, and job queue depth. Alert when the nightly backup fails. Never include note text in spans.
- [ ] **CI for core flows.** Run the first-card, cloze, queue and transfer checks on PostgreSQL. Smoke-test the packaged app, including a direct refresh on a deck URL.
