<script lang="ts">
  import { invalidateAll } from '$app/navigation';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import Plan from './Plan.svelte';
  import DailyActions from '#lib/components/DailyActions.svelte';
  import EmptyState from '#lib/components/EmptyState.svelte';
  import PageHeader from '#lib/components/PageHeader.svelte';
  import FlaggedNotes from '#lib/components/FlaggedNotes.svelte';
  import ReviewTrainer from '#lib/components/ReviewTrainer.svelte';
  import type { PageData } from './$types';

  let { data }: { data: PageData } = $props();
  const deck = $derived(data.decks?.find(d => d.id === data.deckId));
  const dueDecks = $derived(data.decks?.filter(d => d.dueCount) ?? []);
  const due = $derived(dueDecks.reduce((sum, d) => sum + d.dueCount, 0));
</script>

<svelte:head><title>{deck?.name ?? (data.session ? 'Daily review' : 'Review')} | Orin</title></svelte:head>

{#if !data.decks}
  <div class="alert" role="alert">
    Could not load your decks.
    <button class="btn btn-primary" onclick={() => invalidateAll()}>Retry</button>
    <a class="btn" href="/decks">Decks</a>
  </div>
{:else if data.deckId && !deck}
  <p>Deck unavailable. <a class="link" href="/review">Choose another deck</a></p>
{:else if !data.decks.length}
  <EmptyState icon="layers" title="Start with a deck" description="Create a few flashcards or bring in a deck you already have.">
    {#snippet actions()}
      <a class="btn btn-primary" href="/decks">Open decks</a>
      <a class="btn btn-soft" href="/transfer">Import a deck</a>
    {/snippet}
  </EmptyState>
{:else if deck || data.session}
  {#key [data.deckId, data.session, data.practice, JSON.stringify(data.custom)].join('/')}
    <ReviewTrainer custom={data.custom} {deck} decks={data.decks} practice={data.practice} quick={data.session === 'quick'} />
  {/key}
{:else}
  <section class="mx-auto max-w-3xl space-y-5">
    {#if due}
      <PageHeader eyebrow="Today" title={due === 1 ? '1 card due' : due + ' cards due'}
        description={dueDecks.length > 1 ? 'Mix cards from ' + dueDecks.length + ' decks or choose one below.' : 'Review at your own pace.'}>
        {#snippet actions()}<DailyActions {due} />{/snippet}
      </PageHeader>
    {:else}
      <PageHeader eyebrow="Today" title="Nothing due" description="Practice leaves your schedule unchanged." />
    {/if}
    <Plan decks={data.decks}/>
    <a href="/offline" data-sveltekit-reload class="btn btn-soft w-full">Offline review · Save or sync cards</a>
    <h2 class="pt-3 text-lg font-semibold">Choose a deck</h2>
    <div class="surface divide-y divide-base-300 rounded-2xl">
      {#each data.decks as d (d.id)}
        <div class="flex items-center justify-between gap-3 p-4 sm:p-5">
          <div class="min-w-0">
            <h2 class="font-semibold [overflow-wrap:anywhere]">{d.name}</h2>
            <p class="mt-1 text-sm text-base-content/65">{d.cardCount ? (d.dueCount ? d.dueCount + ' due now' : 'Caught up') : 'No cards yet'}</p>
          </div>
          {#if d.cardCount}
            <a class={['btn shrink-0 btn-primary', { 'btn-soft': !d.dueCount }]} href="/review?deck={d.id}{d.dueCount ? '' : '&practice=1'}">
              {d.dueCount ? 'Study' : 'Practice'} <ArrowRight size={16} />
            </a>
          {:else}
            <a class="btn" href="/decks/{d.id}">Add note</a>
          {/if}
        </div>
      {/each}
    </div>
    <FlaggedNotes decks={data.decks} />
  </section>
{/if}
