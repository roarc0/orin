import { deckClient } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ url }) => {
  const deckId = url.searchParams.get('deck');
  const practice = !!deckId && url.searchParams.get('practice') === '1';
  const requested = url.searchParams.get('session');
  const session = !deckId && (requested === 'quick' || requested === 'all') ? requested : null;
  try {
    const { decks } = await deckClient.listDecks({});
    return { deckId, practice, session, decks: decks.sort((a, b) => b.dueCount - a.dueCount) };
  } catch {
    return { deckId, practice, session, decks: null };
  }
};
