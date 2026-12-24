import { clients } from '#lib/api/client.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
  const { deckClient } = clients(fetch);
  const res = await deckClient.listDecks({});
  return { decks: res.decks };
};
