type Deck = { dueCount:number; newCount:number; heldCount:number; newLimit:number };
type Day = { daysAgo:number; reviews:number; missed:number; introduced:number };

export function pace(deck:Deck, days:Day[], today:string, date:string) {
  // Date-only arithmetic avoids daylight-saving shifts. Reserve exam day for review.
  const remaining = (Date.parse(date)-Date.parse(today))/86400000;
  const window = Math.max(1,remaining);
  const recent = days.filter(d=>d.daysAgo<7);
  const seen = recent.reduce((sum,d)=>sum+d.reviews,0);
  const misses = recent.reduce((sum,d)=>sum+d.missed,0);
  const done = recent.find(d=>d.daysAgo===0)?.introduced ?? 0;
  const unseen = deck.newCount+deck.heldCount;
  const reviews = deck.dueCount-deck.newCount;
  const daily = Math.ceil((unseen+done)/window);
  const fresh = Math.min(deck.newCount, Math.max(0,daily-done));
  const count = fresh+reviews;
  const blocked = deck.newLimit>=0 && unseen>deck.newCount+deck.newLimit*(window-1);
  return {remaining,daily,done,unseen,reviews,fresh,count,blocked,
    minutes: Math.ceil(count*(1+(seen?misses/seen:0))/4)};
}
