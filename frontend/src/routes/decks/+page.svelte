<script lang="ts">
  import { tick } from 'svelte';
  import { goto, invalidateAll } from '$app/navigation';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import Inbox from '@lucide/svelte/icons/inbox';
  import Plus from '@lucide/svelte/icons/plus';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { deckClient } from '#lib/api/client.ts';
  import { activity, inbox, isActive, pendingCount } from '#lib/agent.svelte.ts';
  import Landscape from '#lib/components/Landscape.svelte';
  import DailyActions from '#lib/components/DailyActions.svelte';
  import DeckCard from '#lib/components/DeckCard.svelte';
  import TransferPanel from '#lib/components/TransferPanel.svelte';
  import { deckColors, deckIcons, deckTint } from '#lib/deckAppearance.ts';
  import type { PageData } from './$types';

  let { data }: { data: PageData } = $props();
  let dialog: HTMLDialogElement;
  let mode = $state<'create' | 'edit' | 'delete'>('create');
  let target = $state<Deck | null>(null);
  let saving = $state(false);
  let error = $state('');
  let name = $state('');
  let description = $state('');
  let color = $state('');
  let icon = $state('');
  let query = $state('');

  const decks = $derived([...data.decks].sort((a,b) => b.dueCount - a.dueCount));
  const visible = $derived(decks.filter(d => d.name.toLowerCase().includes(query.trim().toLowerCase())));
  const dueDecks = $derived(decks.filter(d => d.dueCount));
  const due = $derived(decks.reduce((sum, d) => sum + d.dueCount, 0));
  const cards = $derived(decks.reduce((sum, d) => sum + d.cardCount, 0));
  const draft = $derived(activity.jobs.find(isActive));
  const pending = $derived(pendingCount(inbox()));
  const title = $derived({ create: 'Add deck', edit: 'Rename and style', delete: 'Delete deck?' }[mode]);

  async function open(next: typeof mode, deck: Deck | null = null) {
    mode = next;
    target = deck;
    name = deck?.name ?? '';
    description = deck?.description ?? '';
    color = deck?.color ?? '';
    icon = deck?.icon ?? '';
    error = '';
    await tick();
    dialog.showModal();
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving || (mode !== 'delete' && !name.trim())) return;
    saving = true;
    try {
      if (mode === 'delete') {
        await deckClient.deleteDeck({ id: target!.id });
        dialog.close();
        await invalidateAll();
      } else if (mode === 'edit') {
        await deckClient.updateDeck({ id: target!.id, name: name.trim(), description: description.trim(), color, icon });
        dialog.close();
        await invalidateAll();
      } else {
        const { deck } = await deckClient.createDeck({ name: name.trim(), description: description.trim(), color, icon });
        dialog.close();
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
        <button class="btn btn-primary" onclick={() => open('create')}><Plus size={17} /> Create a deck</button>
      {/if}
      <a class="btn btn-ghost" href="/transfer">Import a deck</a>
      {#if !decks.length}<a class="btn btn-ghost" href="/agent"><Sparkles size={16} /> Build with AI</a>{/if}
    {/if}
  </div>
</section>

{#if pending}
  <a class="surface mt-4 flex items-center gap-3 rounded-xl px-4 py-3 text-sm shadow-none hover:border-primary/50" href="/agent?inbox=all">
    <Inbox size={18} class="shrink-0 text-primary" />
    <span class="flex-1 font-semibold">Agent inbox</span>
    {#if draft}<span class="hidden text-base-content/65 sm:inline">Generating more cards…</span>{/if}
    <span class="font-medium text-primary">{pending} pending</span>
    <ArrowRight size={16} class="shrink-0 text-primary" />
  </a>
{:else if draft}
  <a class="surface mt-4 flex items-center gap-3 rounded-xl px-4 py-3 text-sm shadow-none hover:border-primary/50" href="/agent?job={draft.id}">
    <Sparkles size={17} class="shrink-0 text-primary" />
    <div class="min-w-0 flex-1">
      <p class="truncate font-semibold">{draft.title}</p>
      <p class="truncate text-base-content/65">{draft.step} · {draft.completed} of {draft.total} steps</p>
    </div>
    <span class="font-medium text-primary">View progress</span>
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
        <button class="btn border-base-300 bg-base-100 shadow-none" onclick={() => open('create')}><Plus size={17} /> Add deck</button>
        <TransferPanel compact />
      </div>
    </div>
    {#if decks.length > 6 || query}
      <input type="search" class="input mb-4 w-full" aria-label="Search decks" placeholder="Search decks" bind:value={query} />
    {/if}
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each visible as deck (deck.id)}
        <DeckCard {deck} onedit={(d) => open('edit', d)} ondelete={(d) => open('delete', d)} />
      {:else}
        <p>No matching decks.</p>
      {/each}
    </div>
  </section>
{/if}

<dialog class="modal" bind:this={dialog} aria-labelledby="dialog-title" oncancel={(e) => saving && e.preventDefault()}>
  <form class="modal-box space-y-5" onsubmit={save}>
    <h2 id="dialog-title" class="text-xl font-semibold">{title}</h2>
    {#if mode === 'delete'}
      <p>Deleting <strong>{target?.name}</strong> permanently removes all its notes, cards and review history.</p>
    {:else}
      <label class="grid gap-2 text-sm font-medium">Name
        <input id="deck-name" class="input w-full" placeholder="Italian vocabulary" bind:value={name} required />
      </label>
      <label class="grid gap-2 text-sm font-medium">Description (optional)
        <textarea id="deck-description" class="textarea w-full" placeholder="What are you studying?" bind:value={description}></textarea>
      </label>
      <fieldset class="grid gap-2">
        <legend class="mb-2 text-sm font-medium">Color</legend>
        <div class="flex flex-wrap gap-2">
          {#each deckColors as c (c)}
            <label class="swatch" style={c ? `--swatch: var(--color-${c})` : ''} title={c || 'Default'}>
              <input class="sr-only" type="radio" name="color" value={c} bind:group={color} aria-label={c || 'Default color'} />
            </label>
          {/each}
        </div>
      </fieldset>
      <fieldset class="grid gap-2">
        <legend class="mb-2 text-sm font-medium">Icon</legend>
        <div class="grid grid-cols-6 gap-1.5 sm:grid-cols-9">
          {#each Object.entries(deckIcons) as [key, Icon] (key)}
            <label class="icon-option grid aspect-square place-items-center rounded-lg border border-transparent text-base-content/70"
              style={icon === key || (!icon && key === 'layers') ? deckTint(color || 'primary') : ''} title={key}>
              <input class="sr-only" type="radio" name="icon" value={key === 'layers' ? '' : key} bind:group={icon} aria-label={key} />
              <Icon size={18} />
            </label>
          {/each}
        </div>
      </fieldset>
    {/if}
    {#if error}<p role="alert" class="text-error">{error}</p>{/if}
    <div class="flex justify-end gap-2">
      <button class="btn btn-ghost" type="button" disabled={saving} onclick={() => dialog.close()}>Cancel</button>
      <button class="btn {mode === 'delete' ? 'btn-error' : 'btn-primary'}" disabled={saving || (mode !== 'delete' && !name.trim())}>
        {{ create: 'Create deck', edit: 'Save', delete: 'Delete' }[mode]}
      </button>
    </div>
  </form>
</dialog>

<style>
  .swatch {
    --swatch: var(--color-base-content);
    width: 1.75rem;
    height: 1.75rem;
    border-radius: 9999px;
    cursor: pointer;
    background: color-mix(in oklch, var(--swatch) 70%, var(--color-base-100));
    outline-offset: 2px;
  }
  .swatch:has(:checked) {
    outline: 2px solid var(--swatch);
  }
  .swatch:has(:focus-visible), .icon-option:has(:focus-visible) {
    outline: 2px solid var(--color-primary);
  }
  .icon-option {
    cursor: pointer;
  }
  .icon-option:hover {
    background: var(--color-base-200);
  }
  .hero-panel {
    background: linear-gradient(105deg, var(--color-base-100) 20%, color-mix(in oklch, var(--color-primary) 10%, var(--color-base-100)));
  }
</style>
