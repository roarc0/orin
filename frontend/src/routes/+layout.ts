import { redirect } from '@sveltejs/kit';
import { Code, ConnectError } from '@connectrpc/connect';
import { bindAccount, clients } from '#lib/api/client.ts';
import type { LayoutLoad } from './$types';

export const ssr = false;
export const prerender = false;

export const load: LayoutLoad = async ({ fetch, url }) => {
  if (url.pathname === "/offline") return { user:null, mode:"offline" };
  const { userClient } = clients(fetch);
  try {
    const { user, mode } = await userClient.getCurrentUser({}, { timeoutMs: 10000 });
    if (!user) throw Error('Could not load your account.');
    bindAccount(mode === 'google' ? user.id : '');
    return { user, mode };
  } catch (e) {
    if (!(e instanceof ConnectError && e.code === Code.Unauthenticated)) throw e;
    if (url.pathname !== '/login') redirect(307, '/login');
    return { user: null, mode: 'google' };
  }
};
