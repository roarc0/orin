<script lang="ts">
  import BookOpen from '@lucide/svelte/icons/book-open';
import MoreVertical from '@lucide/svelte/icons/more-vertical';
import Pencil from '@lucide/svelte/icons/pencil';
import Play from '@lucide/svelte/icons/play';
import Trash2 from '@lucide/svelte/icons/trash-2';
  import type { Deck } from '$api/deck/v1/deck_pb.js';

  let {
    deck,
    ondelete,
    onrename,
  }: {
    deck: Deck;
    ondelete: (deck: Deck) => void;
    onrename: (deck: Deck) => void;
  } = $props();

  const progress = $derived(deck.cardCount > 0 ? Math.max(0, Math.min(100, Math.round(((deck.cardCount - deck.dueCount) / deck.cardCount) * 100))) : 0);
</script>

<article class="surface group flex min-h-56 flex-col p-5 transition hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-md">
  <div class="flex items-start justify-between gap-3">
    <div class="rounded-box bg-primary/10 p-3 text-primary">
      <BookOpen size={24} />
    </div>
    <div class="dropdown dropdown-end">
      <button class="btn btn-ghost btn-sm btn-square" type="button" aria-label="Deck actions">
        <MoreVertical size={18} />
      </button>
      <div class="dropdown-content z-10 mt-2 w-44 rounded-box border border-base-300 bg-base-100 p-1 shadow-lg">
        <button class="btn btn-ghost btn-sm w-full justify-start" type="button" onclick={() => onrename(deck)}>
          <Pencil size={16} />
          Rename
        </button>
        <button class="btn btn-ghost btn-sm w-full justify-start text-error" type="button" onclick={() => ondelete(deck)}>
          <Trash2 size={16} />
          Delete
        </button>
      </div>
    </div>
  </div>

  <div class="mt-5 flex-1">
    <a class="text-xl font-semibold hover:text-primary" href="/decks/{deck.id}">{deck.name}</a>
    {#if deck.description}
      <p class="mt-2 line-clamp-2 text-sm leading-6 text-base-content/65">{deck.description}</p>
    {:else}
      <p class="mt-2 text-sm leading-6 text-base-content/45">No description yet.</p>
    {/if}
  </div>

  <div class="mt-5 space-y-4">
    <div>
      <div class="mb-2 flex items-center justify-between text-xs font-medium text-base-content/60">
        <span>{progress}% retained</span>
        <span>{deck.cardCount} cards</span>
      </div>
      <progress class="progress progress-primary h-2 w-full" value={progress} max="100"></progress>
    </div>

    <div class="flex items-center justify-between gap-3">
      <div class="badge {deck.dueCount > 0 ? 'badge-warning' : 'badge-success'} badge-outline">
        {deck.dueCount} due
      </div>
      <a class="btn btn-primary btn-sm" href="/review?deck={deck.id}" aria-label="Study {deck.name}">
        <Play size={16} />
        Study
      </a>
    </div>
  </div>
</article>
