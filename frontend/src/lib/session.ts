type Card = { id:string; isDue:boolean };

// An early refresher appears after this many due cards.
const refreshEvery = 6;
// A missed card returns after a few others, like Anki's learning steps but counted in cards.
const retryGap = 5;
const maxRetries = 2;

export const clock = (seconds:number) => Math.floor(seconds/60)+':'+String(seconds%60).padStart(2,'0');

/** Spread refreshers between due cards. With nothing due, refreshers fill the session. */
export function blend<T extends Card>(due:T[], refreshers:T[]) {
  if (!due.length) return {cards:refreshers, rest:[] as T[]};
  const rest = [...refreshers];
  const cards = due.flatMap((card,i) => (i+1)%refreshEvery ? [card] : [card,...rest.splice(0,1)]);
  return {cards, rest};
}

/** Bring a missed card back as practice, so its schedule only records the first answer. */
export function requeue<T extends Card>(queue:T[], card:T, retries:number) {
  return retries>=maxRetries ? queue : queue.toSpliced(retryGap,0,{...card,isDue:false});
}

/** Rebuild a saved queue. Due cards need fresh intervals, practice cards only their contents. */
export function restoreQueue<T extends Card>(ids:string[], due:T[], saved:Map<string,T>) {
  const fresh = new Map(due.map(c=>[c.id,c]));
  const queue = ids.flatMap(id => {
    const card = fresh.get(id) ?? saved.get(id);
    return card && (fresh.has(id) || !card.isDue) ? [card] : [];
  });
  return [...queue, ...due.filter(c=>!ids.includes(c.id))];
}

// Remember the last choice on this device.
export type Choice = { unit:'minutes'|'cards'; minutes:number; cards:number; decks:string[] };
export const validGoal = (n:unknown): n is number => Number.isInteger(n) && Number(n)>=1 && Number(n)<=100;
const key = (owner:string) => 'orin:session:'+owner;
export function loadChoice(owner:string): Choice {
  let saved: Partial<Choice> = {};
  try { saved = JSON.parse(localStorage.getItem(key(owner)) ?? '{}') ?? {}; } catch { /* Use the defaults. */ }
  const {unit,minutes,cards,decks} = saved;
  return {
    unit: unit==='cards' ? unit : 'minutes',
    minutes: validGoal(minutes) ? minutes : 15,
    cards: validGoal(cards) ? cards : 20,
    decks: Array.isArray(decks) ? decks.filter(id=>typeof id==='string') : []
  };
}
export function saveChoice(owner:string, choice:Choice) {
  try { localStorage.setItem(key(owner),JSON.stringify(choice)); } catch { /* Storage is optional. */ }
}
