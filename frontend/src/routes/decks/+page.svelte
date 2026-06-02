<script lang="ts">
  import { onMount } from 'svelte';
  import { deckClient } from '$lib/api/client';

  let decks = $state<{ id: string; name: string; dueCount: number; cardCount: number }[]>([]);
  let loading = $state(true);
  let error = $state<string | null>(null);

  onMount(async () => {
    try {
      const res = await deckClient.listDecks({});
      decks = res.decks.map(d => ({
        id: d.id,
        name: d.name,
        dueCount: d.dueCount,
        cardCount: d.cardCount,
      }));
    } catch (e: unknown) {
      error = e instanceof Error ? e.message : String(e);
    } finally {
      loading = false;
    }
  });

  async function createDeck() {
    const name = prompt('Deck name');
    if (!name) return;
    try {
      const res = await deckClient.createDeck({ name, description: '' });
      if (res.deck) {
        decks = [...decks, { id: res.deck.id, name: res.deck.name, dueCount: 0, cardCount: 0 }];
      }
    } catch (e: unknown) {
      alert(e instanceof Error ? e.message : String(e));
    }
  }
</script>

<main>
  <h1>Decks</h1>
  {#if loading}<p>Loading…</p>{/if}
  {#if error}<p style="color:red">{error}</p>{/if}
  <button onclick={createDeck}>New Deck</button>
  <ul>
    {#each decks as deck}
      <li>
        <a href="/review?deck={deck.id}">{deck.name}</a>
        <span>({deck.dueCount} due / {deck.cardCount} total)</span>
      </li>
    {/each}
  </ul>
</main>
