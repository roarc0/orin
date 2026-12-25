import { redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent, url }) => {
  const { user, mode } = await parent();
  if (user && (mode !== 'google' || !url.searchParams.has('error'))) redirect(307, '/decks');
};
