import { plain } from './format.ts';
type Card = { front: string; back: string; id?: string; number?: number };

export function question(card: Card) {
  const key = plain(card.front).toLowerCase().replace(/\s+/gu, ' ');
  const text = key.normalize('NFKC').replace(/[.,?!…¿¡،؟。！？"“”]/gu, '').trim();
  const grams = new Set<string>();
  for (let i = 0; i + 2 < text.length; i++) grams.add(text.slice(i, i + 3));
  return { ...card, key, text, grams, numbers: text.match(/\p{N}+/gu)?.join(' ') };
}

type Question = ReturnType<typeof question>;

// Dice overlap of character trigrams catches small rewrites across scripts.
function similarity(a: Question, b: Question) {
  if (a.key === b.key) return 1;
  if (!a.text || !b.text || a.numbers !== b.numbers) return 0;
  if (a.text === b.text) return .99;
  const total = a.grams.size + b.grams.size;
  if (Math.min(a.grams.size, b.grams.size) < Math.max(8, total * .41)) return 0;
  let common = 0;
  for (const gram of a.grams) if (b.grams.has(gram)) common++;
  return 2 * common / total;
}

export function closest(card: Question, deck: Question[], pending: Question[]) {
  let best: Question | undefined;
  let threshold = .82;
  if (!card.key) return;
  for (const group of [deck, pending]) {
    for (const other of group) {
      if (other === card || (card.id && other.id === card.id)) continue;
      const score = similarity(card, other);
      if (score >= threshold) {
        best = other;
        threshold = score;
        if (card.key === other.key) return other;
      }
    }
  }
  return best;
}
