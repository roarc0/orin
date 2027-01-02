# Orin

A modern, open-source flashcard learning platform built for multi-user deployments and cloud-native hosting.

Inspired by Anki, built for teams and self-hosters.

## Quick Start

```bash
just run
```

This starts PostgreSQL, backups, the backend, the frontend and the local model if [configured](#model-setup). The first run also creates `.env` and installs frontend packages. Open the printed UI URL, normally http://localhost:5173. Ctrl-C stops everything except the model.

## Google sign-in

Open the account menu in the upper right. **Appearance** saves your theme and colors to your account. Choose one of eight accent pairs or open **Custom colors** to set primary and secondary colors separately. **Reset colors** restores the current theme’s palette. **System** follows each device’s color scheme. The local development account imports its old browser theme on first use.

1. Choose **Set up Google sign-in** in the local menu. In [Google Cloud](https://console.cloud.google.com/auth/clients), create an OAuth **Web application** for Orin. Register the exact redirect URI shown in the menu, such as `http://localhost:5175/auth/callback`. For a private installation restrict access in Google’s audience settings. Orin accepts any verified user the OAuth app permits, including access to the configured model.
2. In the root `.env`, set `AUTH_MODE=google`, `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`. Keep the secret on the server. Set `ORIN_PUBLIC_URL=http://localhost:5175` for the example above and restart with `just run`, which uses that UI port. Use the printed UI URL. If the port changed, update the registered callback. For a hosted instance set `ORIN_PUBLIC_URL` to its HTTPS origin and serve the frontend, `/auth/` and RPCs on that origin.
3. Choose **Sign in with Google**. The account menu shows your identity and offers **Switch account** and **Sign out**. Orin uses [Google’s stable subject identifier](https://developers.google.com/identity/openid-connect/openid-connect). Each Google identity starts with an empty library. The browser holds an HTTP-only session cookie for up to 30 days. Sign-out revokes that browser session and resets open tabs. Background jobs stay with their owner.

### Privacy and data

Open **Privacy and data** in the account menu to download your data as JSON. Use **Transfer** for a restorable library backup. Agent history stays indefinitely by default. A 30- or 90-day limit lets the worker remove older finished jobs and their drafts on its hourly check, including proposals still awaiting review. Approved notes and saved documents remain.

Google users can permanently delete their Orin account by entering their **Account ID**. This ends its sessions and removes its server library and Agent data. Previous backups and device downloads remain. Signing in again creates an empty library.

### Bring a local library into Google sign-in

Back up PostgreSQL and verify that the backup restores before transferring ownership. In the empty Google account, verify the email and copy the **Account ID** from the menu. Run `just claim-google ACCOUNT_ID` on the server with the original `DEV_AUTH_SUBJECT` and the same database. Reload Orin.

This command moves the local decks with their notes, schedules, review history, undo state, study progress, transfers, agent jobs and proposal drafts in one transaction. Unsent new requests stay with the original account. The local theme and study settings carry over where the destination has no preference. The command refuses to merge into a nonempty library. Signing in alone never moves data.

## Deck library

Use the deck menu to pin a deck, archive it or make a copy with a fresh schedule. Archived decks stay in backups and leave the daily queue. **Rename and style** also lets you assign comma-separated topics and set **New cards / day**. Leave it empty for unlimited, or use zero to pause introductions. A first logged review spends one slot, including Again. Undo returns it. The limit resets at midnight in the time zone saved with the setting. Practice stays available.

Choose **Topics** to assign a topic to several decks, rename it or pick its color. Select multiple topics to see decks matching any of them. **Study selected topics** starts a short due session. **Save filter** remembers the current search, topics, sort order and archive view in your account.

Move a deck or note to Trash and use **Undo** within ten seconds. Later, restore a deck from **Decks → Trash** or a note from **Browse → Trash**. Restore the deck first if both are in Trash. Schedules and review history survive. Trash has no automatic expiry.

The daily ring tracks your daily goal. It is hidden when no goal is set. **Queue details** shows how many cards are waiting. **Learning** covers previously studied cards with fewer than two consecutive successful reviews. **Mature** measures the share with a successful review and an interval of at least 21 days. Topic filters narrow the library list. The daily session covers all active decks.

Use **Mask image** on a deck page to hide labels on a diagram. Draw up to 12 boxes or enter coordinates. Each box creates one basic card with a masked JPEG on the front and the original diagram plus an optional label on the back. Other labels remain visible. These export as regular Anki image cards. The boxes are baked into the image.

On a deck page, choose **Paste a batch** and copy up to 200 tab-separated question and answer pairs (256 KiB total). Preview checks the deck and the pasted rows for matching questions, ignoring case, extra whitespace and supported text formatting. Adding saves the ready rows together and keeps skipped rows in the dialog for correction. Use the regular editor for cloze notes.

Choose **Flagged** on the deck page to narrow the list. Open a note and use the drawer arrows to browse the results. Save or cancel edits before moving to another note.

## Daily review

Choose **Plan for an exam** on Decks to set one active deck and target date per account. Orin prioritizes due reviews and divides unintroduced cards across the days before the exam. The estimate counts first logged reviews today and adds practice time based on the last seven days of misses. Earlier imported history can be incomplete. Sessions are capped at 100 cards. Daily limits still apply and the plan warns when those limits put the date out of reach.

**Coach picks** offers up to ten practice cards across active decks. It checks the last four scheduled ratings in the past 30 days, weighting recent misses and Again more heavily. Two consecutive Good or Easy ratings clear the recommendation. Practice leaves your schedule and recommendations unchanged.

Open **Review**, pick one or more decks and a goal of 1 to 100 minutes or cards. **Study** on a deck opens the same screen with that deck selected. Orin remembers the choice on this device. The session shows the time studied and your goal instead of the number of cards waiting. Second tries count toward a card goal. When you reach the goal, stop or add 5 or 10 minutes or cards. Finishing a session plays a short chime and animation. The first one each day also counts your streak up. Mute the chime on the summary screen. The animation follows the system setting for reduced motion. The timer pauses in hidden tabs and lets you finish the current card.

Orin picks the cards for these sessions:

- **Due cards** come first, as in Anki. Troublesome cards (recently rated Again or Hard, or missed at least twice), regular reviews and new cards are interleaved. Regular reviews start with the most overdue relative to their interval, similar to Anki's relative overdueness order. Daily new-card limits apply.
- **Missed cards** return about five cards later, up to twice per session.
- **Early refreshers** appear after every six due cards and fill the session when nothing is due. They are sampled at random, and each miss makes a card more likely to appear. Easy cards still show up occasionally.

Second tries and early refreshers are practice. Only the first answer to a due card changes its schedule.

Tap a card or press **Space** to reveal an answer. Press **1–4** to rate it from Again to Easy. Each rating shows the interval calculated for that card. After rating, select **Undo** or press **U** or **Z** to change the last rating, including on the summary screen. This restores the original schedule and brings the answer back. A newer rating in another tab replaces the previous undo.

Every revealed card asks for a rating, including in practice and when retrying missed cards. In those rounds your ratings only affect the session summary and which cards you can retry. Your schedule and review history stay unchanged.

Use **?** for shortcuts and **E** or the pencil to edit a note in place. The editor shows both sides. Closing it returns you to the same side of the current card. While editing a cloze note in review, keep the active blank number. Changes apply to queued siblings too.

Press **F** or choose **Flag for edit** to keep studying and fix the note later. Flagged notes appear in the session summary and on **Review**. Saving an edit clears the flag. All blanks on a note share the same flag.

A note is suspended and flagged when one of its cards reaches eight misses, then again every four misses. This works like Anki's leeches, but covers every card on the note. **Rescue** in the flagged list asks the model for a clearer version, which you approve or reject. Approving it, saving an edit or choosing **Resume** returns the note to your reviews. **Undo** right after the rating also resumes it.

Choose **Resume** on **Decks** to continue the last session on another device signed in to the same Orin server and account. This includes quick, custom and practice sessions. Wait for **Synced** before switching. Starting a new session replaces the previous bookmark. Orin saves card IDs, mode, elapsed time at checkpoints, ratings, the unfinished typed answer and the most recent undo reference. It loads current card contents and checks that the rating can still be undone. After finishing, **Retry missed** remains available from Decks until you complete it or start another session.

An outdated tab pauses sync if another device has saved changes. Return to Decks to resume the newer session. Browser storage keeps a fallback bookmark without typed answers. Offline packs have their own sync flow.

### Custom sessions and scheduling

In **Review → More ways to study**, set a card count or a time limit and optionally choose a deck topic. **Due now** updates the schedule. **Weak cards** uses cards missed at least twice and **Recent mistakes** uses misses from the last seven days. Both are practice. The timer pauses in hidden tabs and waits for the current rating before ending the session.

**Goal & scheduling** saves a daily review goal and scheduler per account. Classic remains the default. FSRS uses the library's default weights and replays each card’s logged ratings. Cards without logs start fresh. The comparison counts how many of the next 100 due cards would return within 7 and 30 days if rated Good today. Each card counts once per window. Changing retention or switching back to Classic affects future ratings only. Existing due dates stay in place.

### Offline and mobile

Use the production build on HTTPS or localhost. Install Orin from your browser menu if supported. Under **Review → Offline review**, save up to 20 due cards with a passphrase. Storage space can reduce this count. One encrypted download is available per browser profile. Keep the passphrase and site data until you have synced.

Open **/offline** to unlock the download, including after a restart. Swipe the revealed card left for Again or right for Good, or use any of the four buttons. Ratings sync while this page is unlocked and online. Sign in with the original account if needed. The server uses sync time and skips cards whose due date changed. Remove the download after sync to prepare a new one.

### Note templates

In **Add note**, choose **Vocabulary**, **Medicine** or **General** and open **Customize**, or start with **Design template**. Drag fields or use the move buttons. Choose which extra fields appear on the question and which stay hidden until reveal. Preview text size, emphasis, alignment and color. Set a language code such as `it-IT` per field to guide speech, or leave it blank for automatic detection.

Each note produces a forward card. **Reverse** shows the answer field as the prompt. **Listening** speaks that field and hides its text until reveal. Each direction has its own schedule and the same four ratings. Saving a template makes it available across your account. Existing notes keep their layout until you edit and save them individually.

### Study tools and Anki

Standard review is the default for every subject. Choose **Reverse sides** or **Listen first** to practice from the first line of the answer. Cloze cards keep the blank as the prompt. **Type answer** compares your text to the first answer line or the hidden words. You still decide the rating.

Click the speaker to play the text and click again to stop. Open the settings beside it to change speed, choose a voice or record yourself. Orin splits sentences and changes in writing system, then checks each phrase using the browser’s installed language detector when available. A script hint prevents a translated example from switching a term to an unrelated voice. Short phrases and languages sharing a script can be ambiguous. Auto shows the selected local voice and falls back to the browser language for unrecognized text. Manual choices stay on this device by account, deck, side and detected language. Use **Include example** when the reading or mixed-language example was left out.

**Record yourself** requests microphone permission for up to 15 seconds. Listen to the recording, compare it with the original, and discard it. Leaving the card clears it. Recording requires a supported browser on localhost or HTTPS. Orin never uploads the clip.

For optional neural voices, run an OpenAI-compatible speech service on the browser device. Allow requests from Orin’s origin and set these public Vite variables before starting or building the frontend. Replace the sample values with your service’s model and voice IDs.

```sh
VITE_LOCAL_TTS_URL=http://127.0.0.1:8000/v1/audio/speech
VITE_LOCAL_TTS_MODEL=tts-1
VITE_LOCAL_TTS_VOICES=en=english_voice,it=italian_voice
```

Only loopback URLs are accepted. Selecting **Local AI** sends the played phrases for that language to the configured endpoint as JSON and expects WAV audio. Choose a service you trust. Gemma chat alone does not provide speech synthesis.

Select text in the editor and use **B**, **I** or a color dot. Insert a list, a table or a LaTeX formula and check the live preview. Drop, paste or upload a small PNG, JPEG or WebP. Orin scales uploaded images to at most 1200 pixels and stores them as JPEG. A separate line beginning with `Pronunciation: ` provides an optional reading. These remain ordinary front and back fields.

In **Import, export & backup**, select an Anki package to preview deck names, sample prompts, matching prompts and unsupported content. Create separate decks or add the notes to one existing deck. Skipping matches compares prompts within the package and against the destination, or against the library when creating decks. Existing notes are left unchanged even if the answer differs.

Choose **Export for Anki** from a deck’s menu to preview compatibility and choose a package or a native backup. Orin supports basic, cloze and structured notes. For supported third-party note types, Orin treats the first two fields as question and answer, keeps extra fields and recognizes simple reverse cards. Orin templates include their field order and directions. Listening exports use Anki speech when the answer field has a language code and a visible prompt otherwise.

Legacy and compressed Anki packages support PNG, JPEG, WebP, MP3, WAV and Ogg media up to 2 MiB per file and 64 MiB total expanded references. Exports include local image files and Anki sound references. Arbitrary template HTML, scripts and custom styling may be lost. Anki exports start with fresh schedules. Use a native backup for scheduling, deck settings and history.

### Card tutor

On wide screens the tutor opens beside the card. On smaller screens close the panel to rate. Reveal a card and choose **Ask tutor**, or use **Help with last miss** after rating a card Again. Ask a question, get examples or a mnemonic, or request a rewrite, split or related cards. The configured model receives the current cue, answer, template, question and up to four exchanges from this card. Ordinary chat stays in the review tab. Choose **Save card & open Agent** to start a saved conversation inside review. You can include up to four exchanges, ask follow-ups and approve related cards without leaving the session. Proposals and their requests are saved to the Agent inbox. Approve an edit to keep the current schedule. Cloze and legacy cards without separate front and back fields get new basic cards to protect the original.

Use **Improve answer** to turn a follow-up discussion into a proposed answer. The current question stays in place for editable basic cards. From **Decks**, open **Rescue difficult cards** or filter the browser by **Difficult**. Choose **Rescue** beside a note with two or more lapses, then **Diagnose and simplify** to request a proposal. Compare it with the original, approve or reject it, or use **Split**. For a note with several blanks the tutor focuses on the most frequently missed one.

## Study stats

Open **Stats** for daily reviews, current streak, 30-day recall and the next seven days of scheduled cards. Recall counts Hard, Good and Easy as remembered. Practice and undone ratings are excluded. Streaks continue through yesterday until today ends in the browser's time zone. Select a deck or a day to explore its activity. The forecast includes overdue work today and excludes archived decks, suspended and trashed notes, and new cards held by today’s limit. It does not project future releases from that backlog. History follows the note when it moves between decks.

## Card browser

Open the command palette with **⌘K** or **Ctrl+K** outside a study session. Jump to a deck, study it, audit it, start an Agent request or search cards. **Agent activity** shows background jobs and pending approvals. On mobile, **Study** opens the session setup. **Study 10 due cards** in the palette starts a quick session. Find **Import, export & backup** in the account menu. **Difficult** means at least two lapses. **Duplicates** compares fronts across decks after normalizing punctuation, case and whitespace. Use **Filters** for card type, due date, interval, ease and lapses.

Each row represents a note and all its cloze siblings. Use ↑ and ↓ to move and Enter to open the editor. To change the number of blanks, edit in the deck. Select up to 40 notes on the current page to flag, suspend, move, replace text or move to trash. Preview replacements before applying. **Undo** reverses the last browser change while the page is open. If a selected note changed elsewhere, the whole batch is canceled. **Trash** lets you restore notes while the deck exists. If the whole deck is in Trash, restore it from **Decks → Trash** first.

## Library backup and restore

Open **Import, export & backup** in the account menu or the **⋯** menu beside **Add deck** and choose **Back up library**. For one deck, choose **Export Orin backup** from its menu. Orin reads the JSON back and verifies it before downloading. Keep the file private. It is unencrypted.

Choose **Restore backup** and check the deck names and counts before confirming. Canceling leaves the library untouched. Restoring creates new decks in the current account and adds a number to matching names. If a write fails, the whole import rolls back.

Native JSON transfers are limited to 128 MiB and Anki uploads to 64 MiB. For larger libraries export decks separately or use server backups.

Orin v2 includes deck styles, notes, flags, suspension, active and retired cards, schedules and review history. Older v1 files lack flags, last review times and review history. The backup excludes trash, account settings, undo state, agent jobs and source documents. Use a PostgreSQL backup for full server recovery.

### Automatic server backups

The bundled Compose stack starts a backup service with `just dev`. It takes one snapshot per UTC day while running and catches up on startup. Each dump must restore into an isolated PostgreSQL instance and match the snapshot counts for decks, notes, cards and reviews before rotation. **Transfer** shows the last verification time and warns after 48 hours.

The `backups` Docker volume keeps seven daily and four weekly snapshots. These unencrypted files include all accounts, sessions, trash and documents. Restrict access and keep a separate protected copy off the machine. Removing Compose volumes destroys local backups.

To recover, list snapshots with `docker compose exec backups ls /var/lib/postgresql/data/orin-backups`. Use `docker compose cp` to copy a chosen dump to a private directory. Restore into an empty, isolated PostgreSQL 16 database with `pg_restore --exit-on-error --no-owner --no-acl -d orin_recovery snapshot.dump`. Verify the restored data before switching servers.

## Deck builder

Each account can have three queued or running generation jobs. Plans waiting for approval do not use a slot.

**Deck health** appears when a deck has repeated questions or active notes with at least two lapses. Practice weak cards without changing schedules or choose **Rewrite with AI** to review proposed changes to repeatedly missed cards before applying them. For repeated basic text questions, compare up to 40 notes at once, pick the question and schedule to keep and edit the combined answer. Other copies and their review history go to Trash. The merged note keeps only the selected source. **Undo merge** restores the last batch until you leave the deck or merge again.

From a deck, choose **Audit deck** and confirm the model before starting. Orin checks the deck for repeated prompts and sends note text in batches to the configured model. Editable cards with two or more lapses carry a repeated-miss marker. Expand an edit to compare the original with the proposed card. Review suggested corrections, possible gaps and uncertain claims. Audit findings are suggestions and may be incorrect. Check dated facts against your sources. Only basic text cards support direct corrections. Approve or reject individual proposals or review up to 100 at once.

Orin syncs the unsent text of a new request opened from **Agent**, along with edits to proposals and follow-ups for the current review version. Uploads and search settings stay on the original device until submission. Reopen the job to load changes from another device.

Open **Agent** and describe what you want in one request. Include a count if you care about size. The model plans up to 100 cards. Choose a destination, or use **Improve with AI** on a deck. With a local model, mentioning one deck by name can preselect it. Check the destination before sending. The model gets the deck name and description, up to 40 recent basic cards and the card targets from the previous draft. It uses those examples to match the deck’s level and style. Orin checks the whole deck for matching fronts during generation and again at approval, ignoring case and repeated whitespace. Reworded duplicates can still slip through.

Select **Plan first** to review up to 12 topics, reorder them or edit the public search query before research begins. Clear the query to skip the search. On an existing deck, **Propose new cards only** prevents edits. Approving the plan starts the background job. You still approve each proposed change.

Choose a difficulty or leave it automatic. **Cloze** proposes new notes with one Anki `{{c1::answer}}` blank and an explanation on the back. The normal editor still supports multiple blanks.

Choose a saved template or preset in **Agent** to draft new notes with separate fields. Check and edit the fields before approval. In the structured note editor, **Suggest with AI** sends the current note text to the configured model. Choose **Use suggestion** to update one field, then save the note.

**Attach** accepts up to eight files per request, 20 MB per file and 240,000 extracted characters in total. Supported formats include PDF, DOCX, PPTX, PNG, JPEG, TXT, Markdown and CSV. The browser reads the main text of Word documents and slides and runs English OCR locally on images and PDF pages without embedded text. Check the extracted text for recognition errors. Orin stores extracted text and reusable section summaries in your account’s **Documents** library. The original file stays in the browser. Deleting a document leaves material already copied to jobs and decks in place.

Open a saved document to read extracted pages beside section summaries. For the original layout choose **Show original PDF** and pick the same local file. Select text in the extracted version, then choose **Highlight selection** or **Highlight sentence** in browsers with sentence detection. Orin saves one highlight per page as character offsets. **Ask** sends the selected passage or current page and question to your configured model. Answers stay in the open reader. **Draft cards from highlight** attaches the excerpt to the composer. It becomes a saved document when you send the request.

Open **Original passage** in a document proposal to check the extracted section. On saved cards, reveal the answer and expand **Source** for the passage or web snippet. Multi-page PDFs show the section’s page range. A reference identifies the material used and does not guarantee factual support. Source excerpts are part of the note and can appear in downloaded Orin backups.

**Web** is opt-in. Combine it with documents using **Plan first**. The model turns your request into a short query for English Wikipedia, or Google via Serper if you set `ORIN_SERPER_API_KEY`. Avoid private information in web requests. Orin shows the query and snippets, and flags missing results. Check generated answers even when links are available.

Orin saves completed steps in PostgreSQL. Reopen jobs from **Decks** or **Agent → Conversations**. Search earlier messages, replies or deck names and filter running jobs or pending approvals. Find reusable documents by filename below the request box. After a server restart, the interrupted step can resume after its 30-second lease expires. Cancelled and failed jobs keep progress for manual retry. Changing the model or endpoint pauses existing work until you restore the original settings and retry.

Open **Agent inbox** on the deck list to see pending drafts, or use a deck’s pending badge to review just that deck. Expand a card to compare possible duplicates, read the source summary or edit the proposal. With a card row focused, use ↑ and ↓ to move, **A** to approve, **R** to reject and **E** to edit. The decision shortcuts only act on pending cards.

Automatic checks hold possible duplicates, visible answers, unclear prompts and overloaded cards out of bulk approval. Open a proposal and use **Check with AI** to ask the model to review the draft and its cited material. **Use suggestion** edits the draft. Check it before approving. These checks can miss problems or flag valid questions.

**Approve** saves that card immediately, even while the model is writing the rest. The first approval creates a new deck if needed. You can edit the name and suggested description before that first approval. To change an existing deck’s description, review the suggestion and choose **Update description**. Streaming models show individual cards. Other providers may return a batch at a time.

**Reject** removes a saved addition or restores the original version of an edited note. Orin refuses to remove studied or flagged additions and blocks undo if the card text changed elsewhere. Bulk actions only change pending cards in the current draft. Bulk approval skips possible duplicates in the deck or among the pending cards. The comparison uses front text and can miss paraphrases or flag distinct questions. Open **All** to revisit an earlier decision. Cards that arrive later start pending. Decisions are stored in your account. Unsaved text edits stay in the current tab.

After generation, use **Send follow-up** to ask for more cards or revise a specific number. Optionally explain rejections under **Feedback on rejected cards**. This feedback goes into your next follow-up. Saved cards remain in the deck until you approve the proposed edits. Edits preserve scheduling. Earlier versions are linked in the conversation. Deleting a job keeps saved cards and removes the ability to reverse its changes from that job.

### Model setup

Orin checks `http://127.0.0.1:7342/v1/models` for `gemma-4-12b-it` by default. If Squirrel already runs that model, open **Agent** and look for **Online**. Both apps can use the same endpoint. `just run` uses a server already running there and otherwise starts one, through the sibling Squirrel checkout if it has the model so both apps can share it. Set `ORIN_AI_AUTOSTART=0` to disable this. Requests may queue while the other app is generating.

For independent startup, install `llama-server` on your PATH and set `ORIN_AI_MODEL_FILE` in the root `.env` to an existing GGUF. For the default model, Orin also checks for `gemma-4-12B-it-qat-UD-Q4_K_XL.gguf` in `~/.local/share/orin/models` and the sibling Squirrel checkout's `data/models`. Restart `just run` after configuration changes. **Start local model** appears for an available loopback port with no configured credentials. Orin leaves the process running when it exits. When Orin starts the model first, point Squirrel at the shared endpoint and disable its own auto-start.

For another OpenAI-compatible provider, set `ORIN_AI_URL` (base URL including the API version) and `ORIN_AI_MODEL` (exact model ID). The provider must support `GET /models` and `POST /chat/completions` with JSON object output. Use HTTPS outside loopback. Set `ORIN_AI_KEY` for bearer authentication or `ORIN_AI_USERNAME` and `ORIN_AI_PASSWORD` for Basic authentication. Keep credentials server-side. A remote model receives the material you submit.

Development Agent requests require a loopback connection. For hosted use, choose Google sign-in or a trusted authenticating proxy that strips incoming identity headers and sets the verified user’s headers. Starting a model requires a loopback connection to the server. Outside development, set `ORIN_AI_OPERATOR_ID` to the authorized user’s **Account ID** to allow startup from the UI. No operator setting is needed to use an already running model.

## Requirements

- Go 1.26+
- Node 22.17+
- Docker (for local PostgreSQL)
- [buf](https://buf.build/docs/installation) (proto regeneration)
- [sqlc](https://docs.sqlc.dev/en/stable/overview/install.html) (DB query regeneration)
- [just](https://just.systems) (task runner)

## Development

```bash
just run         # start everything (same as just dev)
just test        # run backend tests
just verify      # disposable PostgreSQL, Go tests and vet, frontend checks, tests and build
just evaluate    # local Gemma exercises, see docs/agent-evaluation.md
just proto       # regenerate proto → Go + TypeScript
just sqlc        # regenerate DB queries
just migrate-up  # apply migrations
just image       # build Docker image
```

## Architecture

- **Backend:** Go 1.26, ConnectRPC, PostgreSQL 16, sqlc, goose
- **Frontend:** Svelte 5, SvelteKit, @connectrpc/connect-web
- **Auth** uses Google OAuth or an external proxy forwarding trusted X-Auth-Subject/Email/Display-Name headers.
- **Scheduling:** SM-2 spaced repetition (4-button: Again/Hard/Good/Easy)
- **Export:** Native JSON v1 format

## License

MIT
