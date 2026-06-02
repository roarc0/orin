<script lang="ts">
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { reviewClient } from '$lib/api/client';
  import { Rating } from '$api/review/v1/review_pb.js';
  // Rating enum: UNSPECIFIED=0, AGAIN=1, HARD=2, GOOD=3, EASY=4

  let cards = $state<{ id: string; fields: Record<string, string>; template: string }[]>([]);
  let current = $derived(cards[0] ?? null);
  let flipped = $state(false);

  const deckId = $derived($page.url.searchParams.get('deck') ?? '');

  onMount(async () => {
    if (!deckId) return;
    const res = await reviewClient.getDueCards({ deckId, limit: 20 });
    cards = res.cards.map(c => ({ id: c.id, fields: c.fields, template: c.template }));
  });

  async function rate(rating: Rating) {
    if (!current) return;
    await reviewClient.submitReview({ cardId: current.id, rating });
    flipped = false;
    cards = cards.slice(1);
  }
</script>

{#if !deckId}
  <p>No deck selected. <a href="/decks">Pick a deck</a>.</p>
{:else if !current}
  <p>No cards due. Well done! <a href="/decks">Back to decks</a>.</p>
{:else}
  <div class="card">
    <p>{current.fields['front'] ?? current.fields['text'] ?? ''}</p>
    {#if flipped}
      <hr />
      <p>{current.fields['back'] ?? ''}</p>
      <div class="buttons">
        <button onclick={() => rate(Rating.AGAIN)}>Again</button>
        <button onclick={() => rate(Rating.HARD)}>Hard</button>
        <button onclick={() => rate(Rating.GOOD)}>Good</button>
        <button onclick={() => rate(Rating.EASY)}>Easy</button>
      </div>
    {:else}
      <button onclick={() => flipped = true}>Show answer</button>
    {/if}
  </div>
{/if}

<style>
  .card { border: 1px solid #ccc; padding: 2rem; max-width: 600px; }
  .buttons { display: flex; gap: 0.5rem; margin-top: 1rem; }
</style>
