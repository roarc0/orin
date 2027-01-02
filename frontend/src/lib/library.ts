export const topics = (s:string) => [...new Set(s.split(',').map(t=>t.trim()).filter(Boolean))];

export function topicColor(name:string, colors:Record<string,string>={}) {
  if(Object.hasOwn(colors,name)) return colors[name];
  let hash=0;
  for (const ch of name) hash=(hash*31+ch.codePointAt(0)!)>>>0;
  return 'oklch(65% 0.16 '+hash%360+')';
}

// The "smart" focus is the daily session with a time or card goal. Only it can span several chosen decks.
export type CustomSession = {focus:string;topic:string;minutes:number;count:number;decks?:string[]};

// Keep card contents off disk. Resume fetches current, account-scoped fields again.
export type Bookmark = {
  deck:string; practice:boolean; quick:boolean; completed:number; ratings:number[];
  custom?:CustomSession|null; extra?:number;
  typed?:string; missed?:string[]; retrying?:boolean;
  last?:{card:string;rating:number;id:string;next:string};
  elapsed?:number; ids:string[]; offset:string; revealed:boolean; mode:string;
};
export function bookmark(owner:string, value?:Bookmark|null): Bookmark|undefined {
  const key='orin:review:'+owner;
  try {
    if (value===null) localStorage.removeItem(key);
    else if (value) localStorage.setItem(key,JSON.stringify({...value,typed:undefined}));
    else {
      return parseBookmark(localStorage.getItem(key) || '');
    }
  } catch { /* Storage is optional in private windows. */ }
}

export function parseBookmark(payload:string): Bookmark|undefined {
  try {
    const row=JSON.parse(payload || 'null');
    const ids=(list:unknown)=>Array.isArray(list) && list.every(id=>typeof id==='string' && id.length<=100);
    if(!row || !ids(row.ids) || !row.ids.length || !ids(row.missed??[]) || !Array.isArray(row.ratings)
      || !row.ratings.every((n:unknown)=>n===null || Number.isSafeInteger(n))
      || typeof row.deck!=='string' || typeof row.offset!=='string' || typeof (row.typed??'')!=='string'
      || ![row.practice,row.quick,row.revealed,row.retrying??false].every(v=>typeof v==='boolean')
      || !['standard','reverse','listen','write'].includes(row.mode)
      || !Number.isSafeInteger(row.completed) || row.completed<0 || !Number.isSafeInteger(row.elapsed??0)
      || !Number.isSafeInteger(row.extra??0)) return;
    if(row.custom && (typeof row.custom.topic!=='string' || !['','weak','recent','coach','smart'].includes(row.custom.focus)
      || !ids(row.custom.decks??[])
      || ![row.custom.minutes,row.custom.count].every(n=>Number.isInteger(n) && n>=0 && n<=100))) return;
    if(row.last && (typeof row.last.card!=='string' || typeof row.last.next!=='string'
      || ![1,2,3,4].includes(row.last.rating) || !/^\d{1,19}$/.test(row.last.id))) return;
    return row;
  } catch { /* Ignore invalid or incompatible progress. */ }
}

export function sessionQuery({minutes,count,decks=[]}:Pick<CustomSession,'minutes'|'count'|'decks'>) {
  const params = new URLSearchParams({session:'smart',[count?'cards':'minutes']:String(count||minutes)});
  if (decks.length) params.set('decks',decks.join(','));
  return params.toString();
}

export function resumeURL(b:Bookmark) {
  const params = new URLSearchParams({resume:'1'});
  if (b.deck) {
    params.set('deck',b.deck);
    if (b.practice) params.set('practice','1');
  }
  if (b.custom?.focus==='smart') return '/review?resume=1&'+sessionQuery(b.custom);
  if (b.custom) {
    const {focus,topic,minutes,count}=b.custom;
    params.set('session','custom');
    params.set(minutes?'minutes':'cards',String(minutes||count));
    if (focus) params.set('focus',focus);
    if (topic) params.set('topic',topic);
  } else if (!b.deck) params.set('session',b.quick?'quick':'all');
  return '/review?'+params;
}
