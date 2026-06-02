<script lang="ts">
  import CheckCircle2 from '@lucide/svelte/icons/check-circle-2';
import Eye from '@lucide/svelte/icons/eye';
import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
import Sparkles from '@lucide/svelte/icons/sparkles';
import Timer from '@lucide/svelte/icons/timer';
  import { Rating } from '$api/review/v1/review_pb.js';

  let {
    card,
    flipped,
    remaining,
    reviewing = false,
    onflip,
    onrate,
  }: {
    card: { id: string; fields: Record<string, string>; template: string };
    flipped: boolean;
    remaining: number;
    reviewing?: boolean;
    onflip: () => void;
    onrate: (rating: Rating) => Promise<void> | void;
  } = $props();

  const front = $derived(card.fields['front'] ?? card.fields['text'] ?? '');
  const back = $derived(card.fields['back'] ?? '');
</script>

<section class="mx-auto w-full max-w-4xl">
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
    <div class="badge badge-primary badge-outline gap-2 py-3">
      <Timer size={14} />
      {remaining} in queue
    </div>
    <div class="text-sm text-base-content/60">{flipped ? 'Rate the recall quality' : 'Read the prompt, then reveal the answer'}</div>
  </div>

  <div class="surface min-h-[28rem] p-5 md:p-8">
    <div class="flex min-h-[22rem] flex-col">
      <div class="flex-1">
        <p class="text-xs font-semibold uppercase tracking-wide text-primary">Front</p>
        <div class="mt-4 whitespace-pre-wrap text-2xl font-semibold leading-10 md:text-4xl md:leading-[3.25rem]">
          {front || 'Empty front'}
        </div>
      </div>

      {#if flipped}
        <div class="divider my-6"></div>
        <div class="flex-1">
          <p class="text-xs font-semibold uppercase tracking-wide text-secondary">Back</p>
          <div class="mt-4 whitespace-pre-wrap text-xl leading-9 text-base-content/85 md:text-3xl md:leading-[2.75rem]">
            {back || 'Empty back'}
          </div>
        </div>
      {/if}
    </div>

    {#if flipped}
      <div class="mt-6 grid gap-2 sm:grid-cols-4">
        <button class="btn btn-error" type="button" disabled={reviewing} onclick={() => onrate(Rating.AGAIN)}>
          <RotateCcw size={18} />
          Again
        </button>
        <button class="btn btn-warning" type="button" disabled={reviewing} onclick={() => onrate(Rating.HARD)}>
          <Timer size={18} />
          Hard
        </button>
        <button class="btn btn-success" type="button" disabled={reviewing} onclick={() => onrate(Rating.GOOD)}>
          <CheckCircle2 size={18} />
          Good
        </button>
        <button class="btn btn-accent" type="button" disabled={reviewing} onclick={() => onrate(Rating.EASY)}>
          <Sparkles size={18} />
          Easy
        </button>
      </div>
    {:else}
      <div class="mt-6 flex justify-end">
        <button class="btn btn-primary btn-lg" type="button" onclick={onflip}>
          <Eye size={20} />
          Show answer
        </button>
      </div>
    {/if}
  </div>
</section>
