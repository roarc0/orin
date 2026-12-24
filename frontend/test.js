// Read-only smoke check against the local Connect API. Run with node test.js <deck-id>.
import assert from 'node:assert/strict';

const deckId = process.argv[2];
assert.ok(deckId, 'Provide a deck ID');
const base = process.env.VITE_API_URL || 'http://localhost:8080';
const response = await fetch(new URL('/note.v1.NoteService/ListNotes', base), {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ deckId }),
});
assert.ok(response.ok, `ListNotes failed with HTTP ${response.status}`);
const { notes = [] } = await response.json();
for (const note of notes) {
  assert.equal(note.deckId, deckId);
  assert.ok(note.id && note.cardTypeId && note.fields);
}
console.log(`Checked ${notes.length} notes`);
