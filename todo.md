# UI TODO

- Add backend support for card templates beyond the hard-coded basic front/back card type used by the current UI.
- Add deck-level review summaries and historical retention metrics; the current API only exposes `card_count` and `due_count`.
- Add a global review queue endpoint if mixed-deck study sessions are desired. The current review API requires a `deck_id`.
- Add import/export screens once transfer job status and file upload flows are exposed in the frontend requirements.
- Add per-card scheduling metadata to the note list if the backend exposes due date, interval, ease, or lapse counts.
