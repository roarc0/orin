# Orin · Product and UX improvements

24 December 2026 · Working tree based on `032a89c` · [Audit scope](#audit-scope)

**Make the first review easy to start and the last one trustworthy.** In a fresh account I created a deck and saved a card. The library said one card was due, the deck said zero, and Review sent me back to the library. I had to type a URL to study. When I answered **Again**, the library reported **100% retained**.

Orin already has useful building blocks. The API can fetch due cards, the scheduler calculates a next review, and one note can generate several cards. The highest return comes from connecting those pieces into a reliable daily routine. Keep the existing visual system and spend the first release on the actions and feedback learners see every day.

## What to ship first

| Priority | Outcome | Scope | Release check |
| --- | --- | --- | --- |
| 1 | Start studying from any deck | Small UI change plus a count query | Reach the first prompt in one click from a due deck |
| 2 | Save notes without losing work | UI and note service | A failed save keeps the draft. A two-blank note produces two usable cards |
| 3 | Trust the end of a session | Review UI and service | All 51 due cards get a turn. A failed fetch offers Retry |
| 4 | Know what affects the schedule | Review UI and service | Practice leaves dates and review history unchanged |
| 5 | Study comfortably on a phone | Layout and controls | Short cards fit with all relevant actions at 375 × 667 |
| 6 | Move a collection safely | Transfer UI and format handling | Unsupported content is flagged before users depend on a file |

Treat the [self-hosting checks](#self-hosting-checks) as a parallel release requirement for anyone distributing Orin. The order above reflects severity and how often the affected action occurs in a study session. It is a product judgment without usage analytics.

## 1. Put Study where the learner already is

**Observed.** Both the deck title and Manage lead to editing. The header opens `/review`, which asks the learner to choose a deck but offers only Open decks. The trainer works at `/review?deck=<id>`. The active UI has no link to it. The library calculates counts in `ListDecks`, while `GetDeck` omits them and the client displays zero.

| Deck state | Primary action | Supporting information |
| --- | --- | --- |
| No notes | Add first note | Show one short example and offer Import |
| Due cards | Study 12 due | Keep Manage beside it |
| Caught up | Practice | Show the next due time in local time |
| Loading failed | Retry | Keep the deck name and explain what failed |

Use the same action on the deck page. Let the Review tab list due decks directly, ordered by due count. Open a newly created deck with the first field focused. After a successful save, offer **Study now** and keep the composer ready for the next note.

Return the same counts from list and detail queries. A note can produce several cards, so counting notes cannot stand in for counting cards. Rerun the review load when the deck in the URL changes, including browser Back.

Verify that one basic note and a note with two distinct blanks show 2 notes on the deck page and 3 cards, all due, in both views. Rate one card and verify both screens show 2 due.

[Deck card](../frontend/src/lib/components/DeckCard.svelte) · [Earlier Study link](../frontend/rec_src/lib/components/DeckCard.svelte#L66) · [Deck handler](../backend/internal/api/deck.go) · [Count queries](../backend/internal/db/queries/decks.sql)

## 2. Make note creation safe and predictable

**Observed.** The composer detects a cloze (fill-in-the-blank) note, disables Extra and enables Add note. The parent still requires a back, returns early and the composer clears the draft. Blocking a basic note's save request also cleared both fields. Separately, changing `c2` to `c3` through the API left the old `cloze_2` card in the queue.

- **Protect the draft first.** Share validation between create and edit. Require two sides for Basic and a complete marker for Cloze. Enable optional Extra and hide the answer section when it is empty. Clear only after a confirmed write. If the write succeeded but refreshing failed, offer to reload the list without resubmitting.
- **Preview the actual cards.** Selecting “Rome” and pressing **Hide selection** should show “The capital of Italy is […]” and **Creates 1 card**. Reuse the trainer's rendering. Explain that repeated numbers hide parts together. Flag malformed markers beside the text.
- **Preserve study history.** Validate fields on the server and save the note and generated cards in one transaction. On edit, match by template, keep unchanged cards and schedules, create new ones and retire removed ones. Review logs cascade on deletion, so warn before permanent removal. Offer a reset when the answer itself changes substantially.

Test by interrupting a cloze note save, retrying once, reviewing the first card and changing the note from `c1 + c2` to `c1 + c3`. Expect one note, two active cards, the same history for `c1` and a fresh `c3`.

[Composer](../frontend/src/lib/components/NoteComposer.svelte) · [Deck editor](../frontend/src/routes/decks/%5Bid%5D/+page.svelte) · [Note service](../backend/internal/notes/service.go) · [Card generation](../backend/internal/notes/cards.go)

## 3. Finish the real queue

**Observed.** With 51 due cards, the app declared “No cards due” after 50 Good ratings. The library still reported 1 due. Blocking the initial request produced both “Failed to fetch” and “You are caught up”.

- For scheduled study, fetch the first batch of remaining due cards again when the buffer empties. The current page token is an offset. Advancing by 50 after grading removes 50 rows from the eligible set and can skip the next 50. For read-only practice, use a stable order and follow pagination through the last page.
- Separate loading, failure, empty deck, caught up and session complete. Show **Retry** on load failure. Keep the answer visible if a rating fails. Only announce completion after a successful check.
- Save the schedule change and review log in one transaction. Give each rating a unique attempt ID so retrying after a lost response cannot count it twice. Check for stale card state when two tabs are open.

Test with 0, 1, 50, 51 and 101 due cards. Simulate a dropped response after a successful rating. Verify one schedule change and one log entry for that attempt.

[Review page](../frontend/src/routes/review/+page.svelte) · [Pagination](../backend/internal/api/review.go) · [Queue query](../backend/internal/db/queries/cards.sql) · [Review writes](../backend/internal/reviews/service.go)

## 4. Explain what each answer does

**Observed.** The page drops `isDue`, so a due card displays Practice. Practice calls the same scheduling endpoint as a due review. I found two review logs after one scheduled answer and one practice answer. The deck's “retained” percentage measures the fraction of cards outside the due queue, which rises even when every answer is Again.

1. Label the session **Scheduled review** or **Practice · dates stay the same**. Keep session mode separate from whether an individual card is due. Start with **Reveal → Next** in practice. Remove the retention bar immediately and show counts instead.
2. Show the next interval below each rating using the server's existing scheduler. For a new card, Again, Hard and Good all currently schedule tomorrow. Distinguish their effects in plain language. Use the returned next due time in the session summary.
3. Offer **Retry missed cards** as a short practice round after review. This gives immediate feedback while preserving the original scheduled result. Test demand before changing the algorithm to add timed relearning steps.
4. Later, report **first-attempt recall** as the share of first scheduled attempts per card per local day rated Hard, Good or Easy. Show the period and sample size. Exclude practice, undo and same-day repeats. Label old data separately because existing logs mix practice and scheduled answers.

[Trainer](../frontend/src/lib/components/ReviewTrainer.svelte) · [Scheduler](../backend/internal/reviews/schedule.go) · [Review log fields](../backend/migrations/00006_review_logs.sql)

## 5. Design the review screen around the next tap

**Observed.** At 375 × 667, Show answer started at y = 752 for “Capital of Italy?”. After scrolling to reveal the answer, Easy was partly below the viewport. The sticky header kept the theme picker visible throughout.

- Reduce the study header to **Exit · Geography · 4 of 12**. Move theme selection out of the study controls. Remove the repeated training description and replace fixed minimum card heights with space that adapts to the viewport.
- Keep Show answer or a two-by-two rating grid within thumb reach. Reserve space below long answers so controls never obscure text. Reset the scroll position for the next prompt.
- Support Space to reveal and 1–4 to rate after reveal. Ignore repeated keys, editable fields, dialogs and pending saves. Give screen reader users a clear announcement when the next prompt arrives.
- Use named dialogs with keyboard focus containment, Escape and focus return. Escape left Add deck open in the walkthrough. Replace the deck deletion message about “backend behavior” with the actual consequence, such as “Delete Geography, its 42 cards and their review history?” Offer Archive as a reversible alternative.

Test short and long cards, zoomed text, keyboard-only navigation, light and dark themes. Verify the last line of every answer remains reachable.

[Layout](../frontend/src/routes/+layout.svelte) · [Deck dialogs](../frontend/src/routes/decks/+page.svelte) · [Deletion behavior](../backend/migrations/00008_review_logs_cascade.sql)

## 6. Distinguish sharing from backup

**Observed.** I exported a two-card cloze note and reimported it into Orin. The Anki package yielded one front card displaying both answers inside raw markers before reveal. Native JSON kept the two templates. It also kept schedule counters on a reviewed card, but the restored copy had no review logs. The backend accepts JSON imports while the file picker accepts packages only.

| User intent | First improvement | Follow-up |
| --- | --- | --- |
| Share one deck | Expose the existing deck export scope in Manage. Show deck name and contents before download | Support cloze templates and warn about unsupported media or fields |
| Move to another Orin instance | Add JSON to the picker and explain what v1 preserves | Version the format for review history and last review time. Test restoration into an empty account |
| Import an existing library | Preview deck names, sample prompts, card counts, warnings and duplicates | Map unusual fields once per note type and allow skipping duplicates |

Immediately flag lossy package exports and offer JSON for preserving cloze cards. For native imports, reject unsupported versions and validate the full file before writing. Commit an import as a unit so a failed run leaves no partial decks. The current naming logic creates numbered copies on repeat imports. Show that choice explicitly.

Test a basic card, a reviewed card, a two-blank cloze, duplicate names and an invalid file. Compare what is hidden before reveal, due dates and history after a round trip. A successful download alone says little about recoverability.

[Transfer panel](../frontend/src/lib/components/TransferPanel.svelte) · [Import and export service](../backend/internal/transfers/service.go) · [Anki package](../backend/internal/transfers/exporters/anki_apkg.go) · [Native JSON](../backend/internal/transfers/exporters/native_json.go)

## Where to go next

**Best next experiment — a short daily session across decks.** Keep Decks as the library and turn Review into a useful Today view. Start with due decks and a single **Study 10** action. A learner with 80 overdue cards can finish a manageable session and see exactly how much remains.

> **Today** · 80 due across 3 decks<br>
> **Study 10**　 Review all　 Choose a deck
>
> **Session complete** · 10 reviewed, 2 marked Again, 70 still due<br>
> **Retry 2 missed**　 Study 10 more　 Finish

This requires an owner-scoped mixed queue. Prioritize overdue reviews, limit new cards separately and space out cards from the same note so one answer does not give away the next. Make the session size a choice. Validate the benefit against one-click deck study before adding more settings.

### More ideas worth testing, in order

| Idea | Smallest useful version | How to judge it |
| --- | --- | --- |
| Fix a confusing card during review | Flag a prompt and open a short edit list at the end, preserving the queue | Can learners correct a typo without losing their place? |
| Undo a mistaken grade | Undo the latest rating using saved prior state. Refuse if a later review changed that card | Verify date, ease, repetitions, lapses and history all revert together |
| Find and organize notes | Search both sides, filter Basic/Cloze and show the next due date. Add server pagination as libraries grow | Find and edit one imported note among 1,000 without scanning the table |
| Capture a batch quickly | Paste tab-separated question and answer pairs, preview them and highlight duplicates | Save 20 pairs in one operation and recover individual bad rows |
| Rescue repeatedly missed cards | List prompts with repeated lapses and suggest splitting, rewriting or pausing them | Track subsequent first-attempt recall alongside how often cards get paused |
| Plan the week | Show a seven-day due forecast beside recent review counts | Can a learner anticipate a heavy day and choose a smaller new-card intake? |
| Share with a class or team | Start with a content-only deck copy. Each learner owns their schedule | Two learners study independently without exchanging personal history |

Hold off on a scheduler replacement until review data separates practice from scheduled work. Defer real-time collaboration and offline writes until ownership, retries and conflicting edits are reliable. For authoring, try preview and batch entry before investing in automatic card generation.

## How to tell whether this helped

Run three unassisted tasks with new and returning learners. Ask them to create and review a first card, finish a short session and explain what remains, then import a deck and check a hidden answer. Record where they hesitate and whether they can predict the next review.

| Measure | Definition | Desired direction |
| --- | --- | --- |
| First study success | Share of people who save or import a first card and complete a scheduled rating in the same visit | Up |
| Time to first prompt | Median time from opening a library with due cards to seeing a prompt | Down |
| False completion | Sessions claiming “caught up” with eligible cards remaining at the completion check | Zero |
| Return to study | Share of first-time reviewers who complete another scheduled review within seven days, among those with cards due in that period | Up |

Start with the walkthrough and automated regression tests. Establish a baseline before choosing growth targets. If collecting usage data, keep it opt-in for self-hosters and exclude note text, deck names and file contents.

## Self-hosting checks

The [README](../README.md) names self-hosters as a core audience. Test one clean install with a fresh database and a browser on another machine.

- **Serve the built app.** In a local Go binary with the built frontend copied in, authenticated requests returned 200 for `/` and 404 for the referenced JavaScript, CSS, `/decks` and `/review`. Include SvelteKit's `_app` directory in [Go embedding](../backend/internal/frontend/embed.go) and add a [navigation fallback](../backend/internal/api/server.go) for client routes. Preserve real asset and RPC errors. Default the [API client](../frontend/src/lib/api/client.ts) to the serving origin for hosted builds.
- **Verify startup and readiness.** The [runtime image](../Dockerfile) copies the binary without the migration directory read by [startup](../backend/cmd/server/main.go). Package migrations, align the builder with [go.mod](../backend/go.mod) and provide writable temporary storage for package transfers. A local request matching the [readiness probe](../deploy/deployment.yaml) returned 401 with the deployment's auth mode. Give the probe a dedicated health path while keeping user routes authenticated.
- **Protect the core flows in CI.** Run the first-card, cloze, queue and transfer checks against PostgreSQL. Build and smoke-test the packaged app, including a direct refresh on a deck URL. Update the quick start to show that `just dev` starts the database and prints the commands for the other two services.

## Audit scope

I tested the working tree, including local deck editor changes, in an isolated copy with synthetic data, PostgreSQL 16, development authentication and Chromium at 1366 × 800 and 375 × 667. The browser walkthrough used the built Svelte app via Vite preview and a loopback-only Go server. I separately tested the Go-embedded frontend with header authentication. I did not deploy Kubernetes, build the final container, open the package in Anki, test physical phones or interview learners.

The frontend build passed with warnings. Go command and internal package tests passed. The full `go test ./...` run initially failed because local untracked `backend/test_db.go` and tracked `backend/test_connect.go` both define `main`. It passed after excluding the local scratch file in the temporary copy. These checks cover the present implementation. The proposed features and their success measures remain hypotheses.
