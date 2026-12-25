<script lang="ts">
  import Eye from '@lucide/svelte/icons/eye';
  import { grades } from '#lib/ratings.ts';
  import type { ReviewCard, Rating } from '$api/review/v1/review_pb.js';
  let { card, revealed=$bindable(), saving, flagging=false, practiceRound=false, advance }:{
    card:ReviewCard; revealed:boolean; saving:boolean; flagging?:boolean; practiceRound?:boolean; advance:(rating:Rating)=>void
  }=$props();
</script>

{#if !revealed}
  <button class="btn btn-primary btn-lg w-full" disabled={saving} onclick={() => revealed = true}>
    <Eye size={19} /> Show answer
    <kbd aria-hidden="true" class="ml-2 hidden rounded border border-current/40 px-2 py-0.5 text-xs sm:block">Space</kbd>
  </button>
{:else}
  <p class="mb-3 text-center text-sm text-base-content/70">{saving ? 'Saving…' : 'How well did you remember?'}</p>
  <p class="mb-2 text-center text-xs opacity-70 [@media(pointer:fine)]:hidden">Swipe left for Again · right for Good</p>
  <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
    {#each grades as grade, i}
      {const days = $derived(card.intervalDays[grade.value])}
      <button class="btn btn-soft relative h-16 flex-col gap-0.5 text-base-content {grade.style}"
        disabled={saving || flagging} onclick={() => advance(grade.value)}>
        <span class="text-base font-semibold">{grade.label}</span>
        {#if !practiceRound && days}
          <span class="text-sm font-medium tabular-nums text-base-content/80">
            {Math.round(days * 10) / 10} {days === 1 ? 'day' : 'days'}
          </span>
        {/if}
        <kbd aria-hidden="true" class="absolute top-2 right-2 hidden rounded border border-current/25 px-1 text-xs sm:block">{i + 1}</kbd>
      </button>
    {/each}
  </div>
{/if}
