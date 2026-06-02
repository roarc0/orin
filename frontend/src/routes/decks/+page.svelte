<script lang="ts">
  import { invalidateAll } from '$app/navigation';
  import Layers3 from '@lucide/svelte/icons/layers-3';
import Plus from '@lucide/svelte/icons/plus';
import Trash2 from '@lucide/svelte/icons/trash-2';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { deckClient } from '$lib/api/client';
  import DeckCard from '$lib/components/DeckCard.svelte';
  import EmptyState from '$lib/components/EmptyState.svelte';
  import PageHeader from '$lib/components/PageHeader.svelte';
  import StatTile from '$lib/components/StatTile.svelte';
  import type { PageData } from './$types';

  let { data }: { data: PageData } = $props();
  let creating = $state(false);
  let showAddModal = $state(false);
  let deletingDeck = $state<Deck | null>(null);
  let saving = $state(false);
  
  let newDeckName = $state('');
  let newDeckDescription = $state('');

  const totalCards = $derived(data.decks.reduce((sum, deck) => sum + deck.cardCount, 0));
  const totalDue = $derived(data.decks.reduce((sum, deck) => sum + deck.dueCount, 0));

  async function createDeck() {
    if (!newDeckName.trim()) return;
    creating = true;
    try {
      await deckClient.createDeck({ name: newDeckName.trim(), description: newDeckDescription.trim() });
      await invalidateAll();
      showAddModal = false;
      newDeckName = '';
      newDeckDescription = '';
    } catch (e: unknown) {
      alert(e instanceof Error ? e.message : String(e));
    } finally {
      creating = false;
    }
  }

  async function deleteDeck() {
    if (!deletingDeck) return;
    saving = true;
    try {
      await deckClient.deleteDeck({ id: deletingDeck.id });
      deletingDeck = null;
      await invalidateAll();
    } catch (e: unknown) {
      alert(e instanceof Error ? e.message : String(e));
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head>
  <title>Decks | Orin</title>
</svelte:head>

<div class="space-y-6">
  <PageHeader
    eyebrow="Library"
    title="Decks"
    description="Create focused decks, keep card counts visible, and jump straight into due reviews."
  >
    {#snippet actions()}
      <button class="btn btn-primary" type="button" onclick={() => showAddModal = true}>
        <Plus size={18} />
        Add deck
      </button>
    {/snippet}
  </PageHeader>

  <section class="grid gap-4 md:grid-cols-3">
    <StatTile label="Decks" value={data.decks.length} icon="layers" />
    <StatTile label="Cards" value={totalCards} icon="book" tone="secondary" />
    <StatTile label="Due now" value={totalDue} icon="clock" tone="accent" />
  </section>



  {#if data.decks.length === 0}
    <EmptyState
      icon="layers"
      title="No decks yet"
      description="Start with one deck for a subject or habit. Add cards on the deck page, then review them when they become due."
    >
      {#snippet actions()}
        <button class="btn btn-primary" type="button" onclick={() => showAddModal = true}>Create a deck</button>
      {/snippet}
    </EmptyState>
  {:else}
    <section class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      {#each data.decks as deck}
        <DeckCard deck={deck} ondelete={(deck) => deletingDeck = deck} />
      {/each}
    </section>
  {/if}
</div>


{#if deletingDeck}
  <div class="fixed inset-0 z-[100] grid place-items-center bg-neutral/50 p-4" role="dialog" aria-modal="true">
    <button class="absolute inset-0" type="button" aria-label="Close" onclick={() => deletingDeck = null}></button>
    <div class="relative z-10 w-full max-w-lg rounded-box border border-base-300 bg-base-100 p-6 shadow-2xl">
      <h2 class="flex items-center gap-2 text-xl font-semibold text-error">
        <Trash2 size={20} />
        Delete deck
      </h2>
      <p class="mt-3 text-sm leading-6 text-base-content/70">
        Delete <strong>{deletingDeck.name}</strong>? This uses the existing delete API and may remove associated cards depending on backend behavior.
      </p>
      <div class="mt-6 flex justify-end gap-2">
        <button class="btn btn-ghost" type="button" onclick={() => deletingDeck = null}>Cancel</button>
        <button class="btn btn-error" type="button" disabled={saving} onclick={deleteDeck}>Delete</button>
      </div>
    </div>
  </div>
{/if}

{#if showAddModal}
  <div class="fixed inset-0 z-[100] grid place-items-center bg-neutral/50 p-4" role="dialog" aria-modal="true">
    <button class="absolute inset-0" type="button" aria-label="Close" onclick={() => showAddModal = false}></button>
    <div class="relative z-10 w-full max-w-xl rounded-box border border-base-300 bg-base-100 p-6 shadow-2xl">
      <h2 class="flex items-center gap-2 text-xl font-semibold mb-5">
        <Plus size={20} />
        Add deck
      </h2>
      <div class="mt-5 grid gap-4">
        <div class="grid gap-2">
          <label class="text-sm font-medium text-base-content/70" for="new-deck-name">Name</label>
          <input id="new-deck-name" class="input input-bordered w-full" placeholder="Core concepts" bind:value={newDeckName} />
        </div>
        <div class="grid gap-2">
          <label class="text-sm font-medium text-base-content/70" for="new-deck-description">Description</label>
          <textarea
            id="new-deck-description"
            class="textarea textarea-bordered min-h-24 w-full resize-y"
            placeholder="Key ideas, definitions, and examples"
            bind:value={newDeckDescription}
          ></textarea>
        </div>
      </div>
      <div class="mt-6 flex justify-end gap-2">
        <button class="btn btn-ghost" type="button" onclick={() => showAddModal = false}>Cancel</button>
        <button class="btn btn-primary" type="button" disabled={creating || !newDeckName.trim()} onclick={createDeck}>
          {#if creating}
            <span class="loading loading-spinner loading-xs"></span>
          {:else}
            Create deck
          {/if}
        </button>
      </div>
    </div>
  </div>
{/if}
