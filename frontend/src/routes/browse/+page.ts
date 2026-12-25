import { clients } from '#lib/api/client.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, parent }) => {
  await parent();
  const { decks } = await clients(fetch).deckClient.listDecks({});
  return { decks };
};
