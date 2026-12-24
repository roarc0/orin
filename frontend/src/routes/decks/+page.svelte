<script lang="ts">
  import { tick } from 'svelte';
  import { goto, invalidateAll } from '$app/navigation';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import Plus from '@lucide/svelte/icons/plus';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { deckClient } from '#lib/api/client.ts';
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

<section class="hero-panel relative isolate overflow-hidden rounded-3xl px-5 py-5 text-white sm:px-10 sm:py-10">
  <svg class="absolute top-1/2 right-[4%] -z-10 hidden w-[34%] -translate-y-1/2 sm:block" viewBox="0 0 360 280" fill="none" aria-hidden="true">
    <circle cx="185" cy="145" r="127" stroke="white" opacity=".18"/>
    <circle cx="185" cy="145" r="105" fill="white" opacity=".08"/>
    <g transform="rotate(-18 160 148)">
      <rect x="65" y="76" width="172" height="128" rx="17" fill="#87e1da"/>
      <rect x="81" y="91" width="172" height="128" rx="17" fill="#9dacf9" stroke="#bccaff"/>
    </g>
    <g transform="rotate(10 200 138)">
      <rect x="111" y="69" width="170" height="129" rx="17" fill="#fff"/>
      <path d="M143 100h47m-47 17h87" stroke="#ccdafa" stroke-width="8" stroke-linecap="round"/>
      <path d="M203 157l13 13 30-34" stroke="#2864df" stroke-width="10" stroke-linecap="round" stroke-linejoin="round"/>
    </g>
    <path d="M83 26q0 26 26 26-26 0-26 26 0-26-26-26 26 0 26-26M288 179q0 20 20 20-20 0-20 20 0-20-20-20 20 0 20-20" fill="#ffda88"/>
  </svg>
  <p class="text-xs font-bold tracking-[.18em] text-white/85 uppercase">{cards ? 'Today' : 'Welcome to Orin'}</p>
  <h1 class="mt-3 text-3xl font-semibold tracking-tight sm:text-4xl">
    {due ? due + (due === 1 ? ' card due' : ' cards due') : cards ? 'All caught up' : 'What will you learn?'}
  </h1>
  <p class="mt-2 text-white/85 sm:max-w-[58%]">
    {#if due}
      {#if dueDecks.length > 1}
        Across {dueDecks.length} decks · Previously studied cards come first.
      {:else}
        <strong class="text-white [overflow-wrap:anywhere]">{decks[0].name}</strong>
      {/if}
    {:else if cards}
      Practice anytime without changing your schedule.
    {:else}
      Add a question and answer to make your first flashcard.
    {/if}
  </p>
  <div class="mt-4 flex flex-wrap sm:mt-6 items-center gap-2">
    {#if due}
      <DailyActions {due} onDark />
    {:else if cards}
      <a class="btn border-0 bg-white text-blue-900 shadow-none hover:bg-blue-50" href="/review">Choose a deck <ArrowRight size={17} /></a>
    {:else}
      {#if decks.length}
        <a class="btn border-0 bg-white text-blue-900" href="/decks/{decks[0].id}">Add first note</a>
      {:else}
        <button class="btn border-0 bg-white text-blue-900" onclick={() => open()}><Plus size={17} /> Create a deck</button>
      {/if}
      <a class="btn btn-ghost hover:bg-white/10" href="/transfer">Import a deck</a>
    {/if}
  </div>
</section>

{#if decks.length}
  <section class="mt-5 sm:mt-8">
    <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-2xl font-semibold tracking-tight">Your decks</h2>
        <p class="text-sm text-base-content/65">{decks.length} {decks.length === 1 ? 'deck' : 'decks'} · {cards} {cards === 1 ? 'card' : 'cards'}</p>
      </div>
      <button class="btn btn-outline border-base-300 bg-base-100" onclick={() => open()}><Plus size={17} /> Add deck</button>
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
  .hero-panel { background: radial-gradient(ellipse at top right, #5d62d9, transparent 62%), linear-gradient(115deg, #173671, #215ac1); }
</style>
