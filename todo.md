# Orin roadmap

## Now — build a deck with Agent

- [ ] Share the existing Gemma 4 process through its OpenAI-compatible endpoint. Verify the model ID, show availability, and support starting a local GGUF independently when the port is free. Never replace or stop Squirrel’s model.
- [ ] Accept a topic, pasted material and multiple PDFs or text files. Keep web research separate and explicit. Show where the material will go before sending it.
- [ ] Split long inputs into sections, summarize each, generate cards in batches, remove duplicates and show the source material used. Treat document and search text as data. Give the model no write tools.
- [ ] Keep jobs and partial results in PostgreSQL under the signed-in user. Restore progress across navigation, reload and server restarts. Allow cancellation, retry and deletion.
- [ ] Review, edit and select draft answers before creating a deck in one transaction. Test cross-account access and double submission.
- [ ] Later, add OCR for scans, richer office documents, excerpt-level citations, cloze drafts, a difficulty control and targeted regeneration of weak cards.
- [ ] Measure long jobs with a representative textbook. Track coverage, unsupported answers, time per section, queue wait and retries without logging the source text.

## Multi-account plan

1. **Identity.** Keep the existing internal user ID as the owner. Today development injects one principal and deployment trusts proxy headers. Choose a trusted sign-in boundary, strip incoming identity headers at the proxy, validate issuer and subject, and test expired sessions and sign-out. Do not merge accounts by email.
2. **Migration.** Back up first. Let the original owner explicitly claim a development library once. Rehearse on a copy and compare note, card, review and job counts. A new identity starts empty.
3. **Account switcher.** Show the active account and its own preferences. On a switch cancel requests, close draft editors, clear cached data and reload the library. Background work stays with the initiating account.
4. **Isolation.** Exercise two users against every read and write, including import, export, undo, job progress, source summaries and publishing. Filter by owner on the server. Keep model start and credential changes restricted to operators.
5. **Limits and privacy.** Add fair per-user queue budgets, job retention settings, account export and deletion with cascade tests. Share inference capacity only. Do not share context, jobs, files, search history or credentials.

## Study experience

- [x] Repair the 355 legacy Anki due dates from the original package, show scheduler intervals and undo the most recent rating.
- [ ] Study statistics, streaks and a retention heatmap. Start with daily reviews, time zone boundaries, first-attempt recall and per-deck summaries. Distinguish missing history from zero activity and exclude undone ratings and practice.
- [ ] Richer Anki imports with safe formatting, images and audio. Show transfer history, progress, unsupported content and recovery options.
- [ ] Advanced card browser with search, filters by type and due date, interval, ease and lapse columns, and reversible bulk actions.
- [ ] Support card templates beyond basic and cloze. Preserve imported fields on edit and export.
- [ ] Installable offline study with a local queue, conflict handling and idempotent review sync.
- [ ] Evaluate FSRS against the current scheduler with an opt-in simulation and a rollback path.

## Patterns worth bringing over from Squirrel

| Idea | Reference in the sibling checkout | Orin application |
| --- | --- | --- |
| Local model lifecycle | backend/internal/localai | Probe before launch, show mismatch and keep a healthy server alive across app restarts. |
| Agent workspace | ui/src/views/agent, backend/internal/store/chat_store.go | Keep source selectors, history and draft controls together. Restore a job from its URL. |
| Narrow context | backend/internal/service/topic_service.go and internal/mcp | Send only the selected source excerpts. Require explicit permission for search. Keep library writes outside the model. |
| Refresh queue | backend/internal/service/continuous_refresh.go and refresh persistence tests | Checkpoint completed work, show progress and recover interrupted jobs without duplicating output. |
| Feature ownership | AGENTS.md feature map, ui/src/pages.ts | Keep feature-specific code and tests together, lazy-load heavy readers, share transport and domain operations. |
| Guardrails | justfile, scripts and UI smoke tests | Add one verification command, disposable seeded databases, mobile and dark-mode screenshots, bundle budgets and a fake provider. |
| Recovery | README recovery procedure | Make backup verification and isolated restore drills repeatable before data changes. |
| Navigation | ui/src/hooks/useWorkspaceRoute.ts | Add quick search for decks, notes and recent jobs with keyboard navigation. |
