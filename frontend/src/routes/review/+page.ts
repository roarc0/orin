import { clients } from '#lib/api/client.ts';
import type { CustomSession } from '#lib/library.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ url, fetch, parent }) => {
  await parent();
  const { deckClient } = clients(fetch);
  const deckId = url.searchParams.get('deck');

  // Preselects a deck on the setup screen.
  const pick = url.searchParams.get('pick');
  const requested = url.searchParams.get('session');
  const session = (requested === 'custom' || requested === 'smart' || !deckId && (requested === 'quick' || requested === 'all')) ? requested : null;
  const focus = url.searchParams.get('focus');
  const bound = (key:string) => Math.min(100,Math.max(1,Math.floor(Number(url.searchParams.get(key))) || 1));
  const chosen = url.searchParams.get('decks')?.split(',').filter(Boolean) ?? [];
  const custom: CustomSession | null = session === 'smart' ? {
    focus: 'smart', topic: '',
    minutes: url.searchParams.has('cards') ? 0 : url.searchParams.has('minutes') ? bound('minutes') : 15,
    count: url.searchParams.has('cards') ? bound('cards') : 0,
    ...(chosen.length ? { decks: chosen } : {})
  } : session === 'custom' ? {
    focus: focus==='coach' || focus==='weak' || focus==='recent' ? focus : '',
    topic: url.searchParams.get('topic') || '',
    minutes: url.searchParams.has('minutes') ? bound('minutes') : 0,
    count: url.searchParams.has('minutes') ? 0 : bound('cards')
  } : null;
  const practice = (!!custom?.focus && session !== 'smart') || (!!deckId && url.searchParams.get('practice') === '1');
  try {
    const { decks } = await deckClient.listDecks({});
    return { custom, pick, deckId, practice, session, decks: decks.filter(d=>!d.archived).sort((a, b) => b.dueCount - a.dueCount) };
  } catch {
    return { custom, pick, deckId, practice, session, decks: null };
  }
};
