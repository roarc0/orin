<script lang="ts">
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import { Rating, ReviewCardFilter } from '$api/review/v1/review_pb.js';
  import { reviewClient } from '$lib/api/client';
  import EmptyState from '$lib/components/EmptyState.svelte';
  import PageHeader from '$lib/components/PageHeader.svelte';
  import ReviewTrainer from '$lib/components/ReviewTrainer.svelte';

  let cards = $state<{ id: string; fields: Record<string, string>; template: string }[]>([]);
  let current = $derived(cards[0] ?? null);
  let flipped = $state(false);
  let loading = $state(true);
  let reviewing = $state(false);
  let error = $state('');

  const deckId = $derived($page.url.searchParams.get('deck') ?? '');

  let practiceAll = $state(false);

  async function fetchCards(filterAll: boolean) {
    if (!deckId) return;
    loading = true;
    error = '';
    try {
      const filter = filterAll ? ReviewCardFilter.ALL : ReviewCardFilter.DUE;
      const res = await reviewClient.getCards({ deckId, limit: 50, filter });
      cards = res.cards.map(c => ({ id: c.id, fields: c.fields, template: c.template }));
      practiceAll = filterAll;
    } catch (e: unknown) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    if (deckId) {
      fetchCards(false);
    } else {
      loading = false;
    }
  });

  async function rate(rating: Rating) {
    if (!current) return;
    reviewing = true;
    try {
      await reviewClient.submitReview({ cardId: current.id, rating });
      flipped = false;
      cards = cards.slice(1);
    } catch (e: unknown) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      reviewing = false;
    }
  }
</script>

<svelte:head>
  <title>Review | Orin</title>
</svelte:head>

<div class="space-y-6">
  <PageHeader
    eyebrow="Training"
    title="Review"
    description="Reveal the answer, grade recall, and move through the due queue with the existing review scheduler."
  >
    {#snippet actions()}
      <a class="btn btn-ghost" href="/decks">
        <ArrowLeft size={18} />
        Decks
      </a>
    {/snippet}
  </PageHeader>

  {#if error}
    <div class="alert alert-error">
      <span>{error}</span>
    </div>
  {/if}

  {#if loading}
    <section class="surface grid min-h-96 place-items-center">
      <span class="loading loading-spinner loading-lg text-primary"></span>
    </section>
  {:else if !deckId}
    <EmptyState
      icon="layers"
      title="Pick a deck to review"
      description="Reviews are deck-scoped in the current API. Choose a deck with due cards to begin a study session."
    >
      {#snippet actions()}
        <a class="btn btn-primary" href="/decks">Open decks</a>
      {/snippet}
    </EmptyState>
  {:else if !current}
    <EmptyState
      icon="check"
      title={practiceAll ? "Done practicing" : "No cards due"}
      description={practiceAll ? "You've reviewed all cards." : "You are caught up for this deck. Add more cards or come back when the scheduler marks cards as due."}
    >
      {#snippet actions()}
        {#if !practiceAll}
          <button class="btn btn-primary" onclick={() => fetchCards(true)}>Practice all cards</button>
        {/if}
        <a class="btn btn-ghost" href="/decks/{deckId}">Back to deck</a>
      {/snippet}
    </EmptyState>
  {:else}
    <ReviewTrainer
      card={current}
      {flipped}
      remaining={cards.length}
      {reviewing}
      onflip={() => flipped = true}
      onrate={rate}
    />
  {/if}
</div>
