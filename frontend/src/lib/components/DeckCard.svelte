<script lang="ts">
  import Layers3 from '@lucide/svelte/icons/layers';
  import MoreVertical from '@lucide/svelte/icons/ellipsis-vertical';
  import Trash2 from '@lucide/svelte/icons/trash';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import type { Deck } from '$api/deck/v1/deck_pb.js';

  let { deck, ondelete }: { deck: Deck; ondelete: (deck: Deck) => void } = $props();
</script>

<article class="surface flex min-w-0 flex-col gap-3 rounded-2xl p-4 sm:gap-4 sm:p-5 shadow-none transition-colors hover:border-primary/40">
  <div class="flex items-center justify-between gap-2">
    <span class="text-base-content/55"><Layers3 size={20} /></span>
    {#if deck.cardCount}
      <span class="ml-auto rounded-full px-3 py-1 text-xs font-semibold {deck.dueCount ? 'bg-primary/10 text-base-content' : 'bg-success/15'}">
        {deck.dueCount ? deck.dueCount + ' due' : 'Caught up'}
      </span>
    {/if}
    <div class="dropdown dropdown-end">
      <button class="btn btn-ghost btn-sm btn-square" type="button" aria-label="Deck actions for {deck.name}">
        <MoreVertical size={18} />
      </button>
      <div class="dropdown-content z-10 mt-2 w-44 rounded-box border border-base-300 bg-base-100 p-1 shadow-lg">
        <button class="btn btn-ghost btn-sm w-full justify-start text-error" type="button" onclick={() => ondelete(deck)}>
          <Trash2 size={16} /> Delete
        </button>
      </div>
    </div>
  </div>
  <div class="flex-1 [overflow-wrap:anywhere]">
    <a class="text-lg font-semibold tracking-tight hover:text-primary" href="/decks/{deck.id}">{deck.name}</a>
    <p class="mt-1 line-clamp-2 text-sm text-base-content/65">
      {deck.cardCount} {deck.cardCount === 1 ? 'card' : 'cards'}{deck.description && deck.description !== 'Imported from external source' ? ' · ' + deck.description : ''}
    </p>
  </div>
  <div class="flex items-center gap-2">
    {#if deck.cardCount}
      <a class="btn btn-soft btn-primary flex-1"
        href="/review?deck={deck.id}{deck.dueCount ? '' : '&practice=1'}">
        {deck.dueCount ? 'Study' : 'Practice'} <ArrowRight size={16} />
      </a>
      <a class="btn btn-ghost" href="/decks/{deck.id}" aria-label="Manage {deck.name}">Manage</a>
    {:else}
      <a class="btn border-base-300 bg-base-100 flex-1" href="/decks/{deck.id}">Add first note <ArrowRight size={16} /></a>
    {/if}
  </div>
</article>
