<script lang="ts">
  import '../app.css';
  import { page } from '$app/state';
  import { onMount } from 'svelte';
  import { activity, watchJobs, isActive } from '#lib/agent.svelte.ts';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import BookOpen from '@lucide/svelte/icons/book-open';
  import Layers3 from '@lucide/svelte/icons/layers';
  import Repeat2 from '@lucide/svelte/icons/repeat-2';
  import ThemeToggle from '#lib/components/ThemeToggle.svelte';

  let { children } = $props();
  const studying = $derived(page.url.pathname === '/review' && !!(page.data.deckId || page.data.session));
  onMount(watchJobs);
  const running = $derived(activity.jobs.filter(isActive).length);
  const links = [
    { href: '/decks', title: 'Decks', icon: Layers3 },
    { href: '/review', title: 'Review', icon: BookOpen },
    { href: '/agent', title: 'Agent', icon: Sparkles },
    { href: '/transfer', title: 'Transfer', icon: Repeat2 },
  ];
</script>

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

<div class="min-h-dvh bg-base-200 text-base-content">
  <header class="border-b border-base-300 bg-base-100" hidden={studying}>
    <div class="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
      <a class="flex items-center gap-2.5 text-xl font-bold tracking-tight" href="/decks" aria-label="Orin decks">
        <span class="grid size-9 place-items-center rounded-xl bg-primary text-primary-content"><Lightbulb size={21} /></span>
        Orin
      </a>
      <nav class="hidden items-center gap-1 md:flex" aria-label="Primary">{@render navigation()}</nav>
      <ThemeToggle />
    </div>
  </header>

  <main class={['mx-auto max-w-6xl px-4 py-5 sm:px-6 lg:px-8 lg:py-8', { 'mobile-space': !studying }]}>
    {@render children()}
  </main>

  {#if !studying}
    <nav class="fixed inset-x-0 bottom-0 z-30 flex justify-evenly border-t border-base-300 bg-base-100 pt-2 pb-[max(.5rem,env(safe-area-inset-bottom))] max-[470px]:[&_svg]:hidden max-[350px]:[&_a]:px-1 md:hidden" aria-label="Mobile primary">
      {@render navigation()}
    </nav>
  {/if}
</div>

<style>
  @media (max-width: 767px) {
    .mobile-space { padding-bottom: calc(5rem + env(safe-area-inset-bottom)); }
  }
</style>
