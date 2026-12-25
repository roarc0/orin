export const topics = (s:string) => [...new Set(s.split(',').map(t=>t.trim()).filter(Boolean))];

export function topicColor(name:string) {
  let hash=0;
  for (const ch of name) hash=(hash*31+ch.codePointAt(0)!)>>>0;
  return 'oklch(65% 0.16 '+hash%360+')';
}

// Keep card contents off disk. Resume fetches current, account-scoped fields again.
export type Bookmark = {
  deck:string; practice:boolean; quick:boolean; completed:number; ratings:number[];
  elapsed?:number; ids:string[]; offset:string; revealed:boolean; mode:string;
};
export function bookmark(owner:string, value?:Bookmark|null): Bookmark|undefined {
  const key='orin:review:'+owner;
  try {
    if (value===null) localStorage.removeItem(key);
    else if (value) localStorage.setItem(key,JSON.stringify(value));
    else {
      const row=JSON.parse(localStorage.getItem(key) || 'null');
      if (row && Array.isArray(row.ids) && row.ids.length && Array.isArray(row.ratings) && typeof row.deck==='string') return row;
    }
  } catch { /* Storage is optional in private windows. */ }
}
