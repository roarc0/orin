import { deckClient } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async () => {
  const res = await deckClient.listDecks({});
  return { decks: res.decks };
};
