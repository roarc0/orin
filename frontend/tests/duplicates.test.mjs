import test from 'node:test';
import assert from 'node:assert/strict';
import { closest, question } from '../src/lib/duplicates.ts';

const q = (front, id) => question({ front, back:'answer', id });

test('compare against the deck, excluding the note being edited', () => {
  const card = q('How much is it?', 'original');
  const same = q('  HOW much   is it?');
  assert.equal(closest(card, [q('How much is it?', 'original')], []), undefined);
  assert.equal(closest(card, [q('How much is it'), same], []), same);
  assert.ok(closest(q('שלום!'), [q('שלום')], []));
});

test('hold similar pending pairs for review without matching a card to itself', () => {
  const a = q('How do you say good morning in Hebrew?');
  const b = q('How do you say “good morning” in Hebrew');
  assert.equal(closest(a, [], [a, b]), b);
  assert.equal(closest(b, [], [a, b]), a);
  assert.ok(closest(a, [q('How do you say good morning in Hebrew please?')], []));
  assert.equal(closest(q('What happened in 1900?'), [q('What happened in 1901?')], []), undefined);
  assert.equal(closest(q('cat'), [q('bat')], []), undefined);
});
