<script lang="ts">
  import '../app.css';
  import Search from '@lucide/svelte/icons/search';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { onMount } from 'svelte';
  import { activity, watchJobs, isActive } from '#lib/agent.svelte.ts';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import BookOpen from '@lucide/svelte/icons/book-open';
  import Layers3 from '@lucide/svelte/icons/layers';
  import Chart from '@lucide/svelte/icons/chart-column';
  import Repeat2 from '@lucide/svelte/icons/repeat-2';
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
  const running = $derived(activity.jobs.filter(isActive).length);
  function quickSearch(e:KeyboardEvent) {
    if (!data.user || studying || !(e.metaKey||e.ctrlKey) || e.key.toLowerCase()!=='k' || document.querySelector('dialog[open]')) return;
    e.preventDefault();
    const input=document.getElementById('library-search') as HTMLInputElement|null;
    if (input) {input.focus();input.select();}
    else void goto('/browse?focus=1');
  }
  const links = [
    { href: '/decks', title: 'Decks', icon: Layers3 },
    { href: '/review', title: 'Review', icon: BookOpen },
    { href: '/agent', title: 'Agent', icon: Sparkles },
    { href: '/stats', title: 'Stats', icon: Chart },
    { href: '/transfer', title: 'Transfer', icon: Repeat2 },
  ];
</script>

<svelte:window onkeydown={quickSearch}/>

{#snippet navigation()}
  {#each links as link}
    <a class="btn btn-ghost gap-1.5 rounded-full px-2 text-sm sm:px-3 font-medium aria-[current=page]:bg-primary/10 aria-[current=page]:text-primary"
      href={link.href} aria-current={page.url.pathname.startsWith(link.href) ? 'page' : undefined}>
      <link.icon size={17} />
      {link.title}
      {#if link.href === '/agent' && running}
        <span class="size-2 rounded-full bg-primary motion-safe:animate-pulse" aria-label="{running} active jobs"></span>
      {/if}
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
        <a class="btn btn-ghost btn-circle btn-sm aria-[current=page]:bg-primary/10 aria-[current=page]:text-primary" aria-label="Search cards" title="Card browser (⌘K)" aria-keyshortcuts="Meta+k Control+k" href="/browse?focus=1" aria-current={page.url.pathname==='/browse'?'page':undefined}><Search size={18}/></a>
        <AccountMenu user={data.user} mode={data.mode} />
      </div>
    </div>
  </header>

  <main class={[page.url.pathname === '/agent' ? 'max-w-[94rem]' : 'max-w-6xl', 'mx-auto px-4 py-5 sm:px-6 lg:px-8 lg:py-8', { 'mobile-space': !studying }]}>
    {@render children()}
  </main>

  {#if !studying}
    <nav class="fixed inset-x-0 bottom-0 z-30 flex justify-evenly border-t border-base-300 bg-base-100 pt-2 pb-[max(.5rem,env(safe-area-inset-bottom))] max-[470px]:[&_svg]:hidden max-[390px]:[&_a]:px-1 max-[350px]:[&_a]:text-xs md:hidden" aria-label="Mobile primary">
      {@render navigation()}
    </nav>
  {/if}
</div>

{/if}

<style>
  @media (max-width: 767px) {
    .mobile-space { padding-bottom: calc(5rem + env(safe-area-inset-bottom)); }
  }
</style>
