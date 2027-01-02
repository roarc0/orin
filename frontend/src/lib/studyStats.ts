type Day = { daysAgo:number; reviews:number; missed:number };
export function recall(reviews:number, missed:number) {
  return reviews ? Math.round((reviews - missed) * 100 / reviews) + '%' : '—';
}

export function summarize(days:Day[]) {
  const daily = new Map<number,Day>();
  let total = 0, missed = 0;
  for (const day of days) {
    const {daysAgo, reviews} = day;
    const prev = daily.get(daysAgo);
    daily.set(daysAgo,{daysAgo,reviews:reviews + (prev?.reviews ?? 0),missed:day.missed + (prev?.missed ?? 0)});
    if (daysAgo < 30) { total += reviews; missed += day.missed; }
  }
  let streak = 0;
  const start = daily.has(0) ? 0 : 1;
  while (daily.has(start + streak)) streak++;
  return {daily, total, streak, today:daily.get(0)?.reviews ?? 0, retention:recall(total,missed)};
}

/** True once per study day, so the streak only counts up after the day's first session. */
export function firstFinishToday(owner:string, today:string) {
  const key = 'orin:streak-shown:'+owner;
  try {
    if (localStorage.getItem(key)===today) return false;
    localStorage.setItem(key,today);
    return true;
  } catch { return false; }
}
