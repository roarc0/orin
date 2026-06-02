import { deckClient, noteClient } from '$lib/api/client';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params }) => {
  const [deckRes, notesRes] = await Promise.all([
    deckClient.getDeck({ id: params.id }),
    noteClient.listNotes({ deckId: params.id }),
  ]);
  return { deck: deckRes.deck, notes: notesRes.notes };
};
