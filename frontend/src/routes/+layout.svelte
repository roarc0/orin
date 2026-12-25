<script lang="ts">
  import {notice} from '#lib/notice.svelte.ts';
  import '../app.css';
  import NavigationTools from '#lib/components/NavigationTools.svelte';

  import { page } from '$app/state';
  import { onMount } from 'svelte';
  import { watchJobs } from '#lib/agent.svelte.ts';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import BookOpen from '@lucide/svelte/icons/book-open';
  import Layers3 from '@lucide/svelte/icons/layers';
  import Chart from '@lucide/svelte/icons/chart-column';

  import AccountMenu from '#lib/components/AccountMenu.svelte';
  import { userClient } from '#lib/api/client.ts';
  import type { LayoutProps } from './$types';

  let { children, data }: LayoutProps = $props();
  const studying = $derived(page.url.pathname === '/review' && !!(page.data.deckId || page.data.session));
  onMount(() => {
    const stop = data.user ? watchJobs() : undefined;
    if (data.mode !== 'google') return stop;
    const id = data.user?.id;
    try {
      if (sessionStorage.getItem('orin-owner') !== id) {
        for (const key of Object.keys(sessionStorage)) {
          if (key.startsWith('draft-')) sessionStorage.removeItem(key);
        }
        sessionStorage.setItem('orin-owner', id ?? '');
      }
    } catch { /* Storage may be disabled. */ }
    const channel = new BroadcastChannel('orin-account');
    channel.onmessage = event => {
      if (event.data !== id) location.replace('/decks');
    };
    channel.postMessage(id);
    const restore = async (e: PageTransitionEvent) => {
      if (!e.persisted) return;
      try {
        if ((await userClient.getCurrentUser({})).user?.id !== id) location.replace('/decks');
      } catch { location.reload(); }
    };
    window.addEventListener('pageshow', restore);
    return () => {
      stop?.();
      channel.close();
      window.removeEventListener('pageshow', restore);
    };
  });
  let menu = $state<AccountMenu>();
  const links = [
    { href: '/decks', title: 'Decks', icon: Layers3 },
    { href: '/review', title: 'Review', icon: BookOpen },
    { href: '/agent', title: 'Agent', icon: Sparkles },
    { href: '/stats', title: 'Stats', icon: Chart },
  ];
</script>



{#snippet navigation()}
  {#each links as link}
    <a class="btn btn-ghost gap-1.5 rounded-full px-2 text-sm sm:px-3 font-medium aria-[current=page]:bg-primary/10 aria-[current=page]:text-primary"
      href={link.href} aria-current={page.url.pathname.startsWith(link.href) ? 'page' : undefined}>
      <link.icon size={17} />
      {link.title}
    </a>
  {/each}
{/snippet}

{#if !data.user || page.url.pathname === '/login'}
  {@render children()}
{:else}
<div class="min-h-dvh bg-base-200 text-base-content">
  <header class="border-b border-base-300 bg-base-100" hidden={studying}>
    <div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
      <a class="flex items-center gap-2.5 text-xl font-bold tracking-tight" href="/decks" aria-label="Orin decks">
        <span class="grid size-9 place-items-center rounded-xl bg-primary text-primary-content"><Lightbulb size={21} /></span>
        Orin
      </a>
      <nav class="hidden items-center gap-1 md:flex" aria-label="Primary">{@render navigation()}</nav>
      <div class="flex items-center gap-1">
        {#if !studying}<NavigationTools account={()=>menu?.show()}/>{/if}
        <AccountMenu bind:this={menu} user={data.user} mode={data.mode} />
      </div>
    </div>
  </header>

  {#if notice.message}
    <div role="status" class={['fixed inset-x-4 top-4 z-[60] mx-auto flex w-fit max-w-sm items-center gap-3 rounded-xl px-4 py-2 text-sm shadow-lg',notice.failed?'bg-error text-error-content':'bg-neutral text-neutral-content']}>
      {notice.message}<button class="btn btn-xs btn-ghost" aria-label="Dismiss notification" onclick={()=>notice.message=''}>×</button>
    </div>
  {/if}
  <main class={[page.url.pathname === '/agent' ? 'max-w-[94rem]' : 'max-w-6xl', 'mx-auto px-4 py-5 sm:px-6 lg:px-8 lg:py-8', { 'mobile-space': !studying }]}>
    {@render children()}
  </main>

  {#if !studying}
    <nav class="fixed inset-x-0 bottom-0 z-30 flex justify-evenly border-t border-base-300 bg-base-100 pt-2 pb-[max(.5rem,env(safe-area-inset-bottom))]  md:hidden" aria-label="Mobile primary">
      {#each links as link}
        <a href={link.href==='/review'?'/review?session=quick':link.href} aria-current={page.url.pathname.startsWith(link.href)?'page':undefined}
          class={['flex min-h-12 min-w-16 flex-col items-center justify-center gap-1 rounded-2xl text-xs font-medium aria-[current=page]:text-primary',link.href==='/review'?'bg-primary px-4 text-primary-content aria-[current=page]:text-primary-content':'']}>
          <link.icon size={18}/>{link.href==='/review'?'Study 10':link.title}
        </a>
      {/each}
    </nav>
  {/if}
</div>

{/if}

<style>
  @media (max-width: 767px) {
    .mobile-space { padding-bottom: calc(5rem + env(safe-area-inset-bottom)); }
  }
</style>
