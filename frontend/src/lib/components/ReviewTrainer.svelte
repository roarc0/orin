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
    card: { id: string; fields: Record<string, string>; template: string; isDue?: boolean };
    flipped: boolean;
    remaining: number;
    reviewing?: boolean;
    onflip: () => void;
    onrate: (rating: Rating) => Promise<void> | void;
  } = $props();

  const front = $derived(card.fields['front'] ?? card.fields['text'] ?? '');
  const back = $derived(card.fields['back'] ?? '');

  const isCloze = $derived(card.template.startsWith('cloze_'));
  const activeClozeId = $derived(isCloze ? card.template.replace('cloze_', '') : '');

  type ClozePart = { type: 'text'; content: string } | { type: 'cloze'; id: string; content: string; hint?: string };

  const parsedCloze = $derived.by(() => {
    if (!isCloze || !front) return [];
    const regex = /\{\{c(\d+)::(.*?)(?:::([^}]*?))?\}\}/gs;
    const parts: ClozePart[] = [];
    let lastIndex = 0;
    let match;
    while ((match = regex.exec(front)) !== null) {
      if (match.index > lastIndex) {
        parts.push({ type: 'text', content: front.slice(lastIndex, match.index) });
      }
      parts.push({ type: 'cloze', id: match[1], content: match[2], hint: match[3] });
      lastIndex = regex.lastIndex;
    }
    if (lastIndex < front.length) {
      parts.push({ type: 'text', content: front.slice(lastIndex) });
    }
    return parts;
  });
</script>

<section class="mx-auto w-full max-w-4xl">
  <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
    <div class="badge badge-primary badge-outline gap-2 py-3">
      <Timer size={14} />
      {remaining} in queue
    </div>
    <div class="badge {card.isDue ? 'badge-success' : 'badge-info'} badge-outline py-3">
      {card.isDue ? 'Due now' : 'Practice'}
    </div>
    <div class="text-sm text-base-content/60">{flipped ? 'Rate the recall quality' : 'Read the prompt, then reveal the answer'}</div>
  </div>

  <div class="surface min-h-[28rem] p-5 md:p-8">
    <div class="flex min-h-[22rem] flex-col">
      <div class="flex-1">
        <p class="text-xs font-semibold uppercase tracking-wide text-primary">Front</p>
        <div class="mt-4 whitespace-pre-wrap text-2xl font-semibold leading-10 md:text-4xl md:leading-[3.25rem]">
          {#if isCloze}
            {#each parsedCloze as part}
              {#if part.type === 'text'}
                {part.content}
              {:else if part.type === 'cloze'}
                {#if part.id === activeClozeId}
                  {#if flipped}
                    <span class="text-primary">{part.content}</span>
                  {:else}
                    <span class="text-primary/70">[{part.hint ? part.hint : '...'}]</span>
                  {/if}
                {:else}
                  {part.content}
                {/if}
              {/if}
            {/each}
          {:else}
            {front || 'Empty front'}
          {/if}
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
