<script lang="ts">
  import { tick } from 'svelte';
  import { goto, invalidateAll } from '$app/navigation';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import Plus from '@lucide/svelte/icons/plus';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { deckClient } from '#lib/api/client.ts';
  import { activity, isActive } from '#lib/agent.svelte.ts';
  import Landscape from '#lib/components/Landscape.svelte';
  import DailyActions from '#lib/components/DailyActions.svelte';
  import DeckCard from '#lib/components/DeckCard.svelte';
  import type { PageData } from './$types';

  let { data }: { data: PageData } = $props();
  let dialog: HTMLDialogElement;
  let deleting = $state<Deck | null>(null);
  let saving = $state(false);
  let error = $state('');
  let name = $state('');
  let description = $state('');
  let query = $state('');

  const decks = $derived([...data.decks].sort((a,b) => b.dueCount - a.dueCount));
  const visible = $derived(decks.filter(d => d.name.toLowerCase().includes(query.trim().toLowerCase())));
  const dueDecks = $derived(decks.filter(d => d.dueCount));
  const due = $derived(decks.reduce((sum, d) => sum + d.dueCount, 0));
  const cards = $derived(decks.reduce((sum, d) => sum + d.cardCount, 0));
  const draft = $derived(activity.jobs.find(isActive) ?? activity.jobs.find(job => job.status === 'ready'));

  async function open(deck: Deck | null = null) {
    deleting = deck;
    error = '';
    await tick();
    dialog.showModal();
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving || (!deleting && !name.trim())) return;
    saving = true;
    try {
      if (deleting) {
        await deckClient.deleteDeck({ id: deleting.id });
        dialog.close();
        await invalidateAll();
      } else {
        const { deck } = await deckClient.createDeck({ name: name.trim(), description: description.trim() });
        dialog.close();
        name = description = '';
        await goto('/decks/' + deck!.id);
      }
    } catch {
      error = 'Could not save your changes. Check your connection and try again.';
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head><title>Decks | Orin</title></svelte:head>

<section class="hero-panel relative isolate overflow-hidden rounded-2xl border border-base-300 p-5 sm:px-9 sm:py-8">
  <Landscape />
  <p class="text-xs font-semibold tracking-[.15em] text-base-content/65 uppercase">{cards ? 'Today' : 'Welcome to Orin'}</p>
  <h1 class="mt-2 text-3xl font-semibold tracking-tight sm:text-4xl">
    {due ? due + (due === 1 ? ' card due' : ' cards due') : cards ? 'All caught up' : 'What will you learn?'}
  </h1>
  <p class="mt-1.5 max-w-[75%] text-sm text-base-content/75 [overflow-wrap:anywhere] sm:max-w-[52%] sm:text-base">
    {#if due}
      {dueDecks.length > 1 ? 'Across ' + dueDecks.length + ' decks' : decks[0].name}
    {:else if cards}
      Practice anytime without changing your schedule.
    {:else}
      Add a question and answer to make your first flashcard.
    {/if}
  </p>
  <div class="mt-5 flex flex-wrap items-center gap-1 sm:gap-2">
    {#if due}
      <DailyActions {due} />
    {:else if cards}
      <a class="btn btn-primary" href="/review">Choose a deck <ArrowRight size={17} /></a>
    {:else}
      {#if decks.length}
        <a class="btn btn-primary" href="/decks/{decks[0].id}">Add first note</a>
      {:else}
        <button class="btn btn-primary" onclick={() => open()}><Plus size={17} /> Create a deck</button>
      {/if}
      <a class="btn btn-ghost" href="/transfer">Import a deck</a>
      {#if !decks.length}<a class="btn btn-ghost" href="/agent"><Sparkles size={16} /> Build with AI</a>{/if}
    {/if}
  </div>
</section>

{#if draft}
  <a class="surface mt-4 flex items-center gap-3 rounded-xl px-4 py-3 text-sm shadow-none hover:border-primary/50" href="/agent?job={draft.id}">
    <Sparkles size={17} class="shrink-0 text-primary" />
    <div class="min-w-0 flex-1">
      <p class="truncate font-semibold">{draft.title}</p>
      {#if isActive(draft)}<p class="truncate text-base-content/65">{draft.step} · {draft.completed} of {draft.total} steps</p>{/if}
    </div>
    <span class="font-medium text-primary">{isActive(draft) ? 'View progress' : 'Review draft'}</span>
    <ArrowRight size={16} class="shrink-0 text-primary" />
  </a>
{/if}

{#if decks.length}
  <section class="mt-5 sm:mt-8">
    <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-xl font-semibold tracking-tight">Your decks</h2>
        <p class="text-sm text-base-content/65">{decks.length} {decks.length === 1 ? 'deck' : 'decks'} · {cards} {cards === 1 ? 'card' : 'cards'}</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <a class="btn btn-ghost" href="/agent"><Sparkles size={16} class="text-primary" /> Build with AI</a>
        <button class="btn border-base-300 bg-base-100 shadow-none" onclick={() => open()}><Plus size={17} /> Add deck</button>
      </div>
    </div>
    {#if decks.length > 6 || query}
      <input type="search" class="input mb-4 w-full" aria-label="Search decks" placeholder="Search decks" bind:value={query} />
    {/if}
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each visible as deck (deck.id)}
        <DeckCard {deck} ondelete={open} />
      {:else}
        <p>No matching decks.</p>
      {/each}
    </div>
  </section>
{/if}

<dialog class="modal" bind:this={dialog} aria-labelledby="dialog-title" oncancel={(e) => saving && e.preventDefault()}>
  <form class="modal-box space-y-5" onsubmit={save}>
    <h2 id="dialog-title" class="text-xl font-semibold">{deleting ? 'Delete deck?' : 'Add deck'}</h2>
    {#if deleting}
      <p>Deleting <strong>{deleting.name}</strong> permanently removes all its notes, cards and review history.</p>
    {:else}
      <label class="grid gap-2 text-sm font-medium">Name
        <input id="new-deck-name" class="input w-full" placeholder="Italian vocabulary" bind:value={name} required />
      </label>
      <label class="grid gap-2 text-sm font-medium">Description (optional)
        <textarea id="new-deck-description" class="textarea w-full" placeholder="What are you studying?" bind:value={description}></textarea>
      </label>
    {/if}
    {#if error}<p role="alert" class="text-error">{error}</p>{/if}
    <div class="flex justify-end gap-2">
      <button class="btn btn-ghost" type="button" disabled={saving} onclick={() => dialog.close()}>Cancel</button>
      <button class="btn {deleting ? 'btn-error' : 'btn-primary'}" disabled={saving || (!deleting && !name.trim())}>
        {deleting ? 'Delete' : 'Create deck'}
      </button>
    </div>
  </form>
</dialog>

<style>
  .hero-panel {
    background: linear-gradient(105deg, var(--color-base-100) 20%, color-mix(in oklch, var(--color-primary) 10%, var(--color-base-100)));
  }
</style>
