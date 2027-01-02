<script lang="ts">
  import { untrack } from 'svelte';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { sessionQuery } from '#lib/library.ts';
  import { loadChoice, saveChoice } from '#lib/session.ts';

  let { decks, owner }: { decks: Deck[]; owner: string } = $props();
  const lengths = [10, 15, 20, 30, 60];
  const options = $derived(decks.filter(d => d.cardCount));
  const last = untrack(() => loadChoice(owner));
  let minutes = $state(last.minutes);
  let picked = $state(untrack(() => last.decks.filter(id => options.some(d => d.id === id))));
  const valid = $derived(Number.isInteger(minutes) && minutes >= 1 && minutes <= 100);
  const ready = $derived(options.some(d => d.dueCount && (!picked.length || picked.includes(d.id))));
  // A large backlog should not greet the learner with its full size.
  const label = (due: number) => due > 20 ? '20+ ready' : due ? due + ' ready' : 'Caught up';
</script>

<section class="surface space-y-6 rounded-2xl p-5 sm:p-7">
  <fieldset>
    <legend class="mb-3 font-semibold">Decks</legend>
    <label class="flex cursor-pointer items-center gap-3 rounded-xl p-3 hover:bg-base-200">
      <input type="checkbox" class="checkbox checkbox-primary" checked={!picked.length} onclick={e => { picked = []; e.currentTarget.checked = true; }}/>
      <span class="font-medium">All decks</span>
    </label>
    <div class="grid max-h-80 overflow-y-auto sm:grid-cols-2">
      {#each options as d (d.id)}
        <label class="flex min-w-0 cursor-pointer items-center gap-3 rounded-xl p-3 hover:bg-base-200">
          <input type="checkbox" class="checkbox checkbox-primary" value={d.id} bind:group={picked}/>
          <span class="min-w-0 flex-1 truncate" title={d.name}>{d.name}</span>
          <span class="shrink-0 text-xs text-base-content/70">{label(d.dueCount)}</span>
        </label>
      {/each}
    </div>
  </fieldset>
  <fieldset>
    <legend class="mb-3 font-semibold">How long?</legend>
    <div class="flex flex-wrap items-center gap-2">
      {#each lengths as n}
        <input type="radio" name="minutes" class="btn" aria-label={n === 60 ? '1 hour' : n + ' min'} value={n} bind:group={minutes}/>
      {/each}
      <label class="input w-28">
        <input type="number" min="1" max="100" aria-label="Session minutes" bind:value={minutes}/>
        <span class="text-xs">min</span>
      </label>
    </div>
    {#if !valid}<p role="alert" class="mt-2 text-sm text-error">Choose 1–100 minutes.</p>{/if}
  </fieldset>
  <div>
    {#if valid}
      <a class="btn btn-primary btn-lg w-full" href={'/review?' + sessionQuery(minutes, picked)} onclick={() => saveChoice(owner, { minutes, decks: picked })}>
        Start studying <ArrowRight size={18}/>
      </a>
    {/if}
    <p class="mt-3 text-center text-sm text-base-content/70">
      {ready ? 'Orin picks the cards. Cards you miss come back more often.' : 'Nothing is due here. Orin will refresh cards you already know.'}
    </p>
  </div>
</section>
