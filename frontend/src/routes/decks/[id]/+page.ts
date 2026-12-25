import { clients } from '#lib/api/client.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params, fetch, parent }) => {
  await parent();
  const { deckClient, noteClient } = clients(fetch);
  const [deckRes, notesRes] = await Promise.all([
    deckClient.getDeck({ id: params.id }),
    noteClient.listNotes({ deckId: params.id }),
  ]);
  return { deck: deckRes.deck, notes: notesRes.notes };
};
