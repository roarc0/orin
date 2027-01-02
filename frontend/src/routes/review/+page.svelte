<script lang="ts">
  import { invalidateAll } from '$app/navigation';
  import { page } from '$app/state';
  import Plan from './Plan.svelte';
  import SessionSetup from './SessionSetup.svelte';
  import EmptyState from '#lib/components/EmptyState.svelte';
  import PageHeader from '#lib/components/PageHeader.svelte';
  import FlaggedNotes from '#lib/components/FlaggedNotes.svelte';
  import ReviewTrainer from '#lib/components/ReviewTrainer.svelte';
  import type { PageData } from './$types';

  let { data }: { data: PageData } = $props();
  const deck = $derived(data.decks?.find(d => d.id === data.deckId));
</script>

<svelte:head><title>{deck?.name ?? (data.session === 'smart' ? 'Study session' : data.session ? 'Daily review' : 'Review')} | Orin</title></svelte:head>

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
    <PageHeader eyebrow="Today" title="What do you want to study?" description="Set a goal that fits your day. You can stop or continue when you reach it." />
    {#key data.pick}<SessionSetup decks={data.decks} owner={page.data.user!.id} pick={data.pick}/>{/key}
    <details>
      <summary class="btn btn-ghost w-full">More ways to study</summary>
      <div class="mt-3 space-y-3">
        <Plan decks={data.decks}/>
        <a href="/offline" data-sveltekit-reload class="btn btn-soft w-full">Offline review · Save or sync cards</a>
      </div>
    </details>
    <FlaggedNotes decks={data.decks} />
  </section>
{/if}
