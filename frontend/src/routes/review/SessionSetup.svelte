<script lang="ts">
  import { untrack } from 'svelte';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { sessionQuery } from '#lib/library.ts';
  import { loadChoice, saveChoice, validGoal } from '#lib/session.ts';

  let { decks, owner, pick }: { decks: Deck[]; owner: string; pick?: string | null } = $props();
  const presets = { minutes: [10, 15, 20, 30, 60], cards: [10, 20, 30, 50, 100] };
  const options = $derived(decks.filter(d => d.cardCount));
  let choice = $state(untrack(() => {
    const last = loadChoice(owner);
    return { ...last, decks: (pick ? [pick] : last.decks).filter(id => options.some(d => d.id === id)) };
  }));
  const amount = $derived(choice[choice.unit]);
  const ready = $derived(options.some(d => d.dueCount && (!choice.decks.length || choice.decks.includes(d.id))));
  const url = $derived('/review?' + sessionQuery({
    minutes: choice.unit === 'minutes' ? amount : 0,
    count: choice.unit === 'cards' ? amount : 0,
    decks: choice.decks
  }));
  // A large backlog should not greet the learner with its full size.
  const label = (due: number) => due > 20 ? '20+ ready' : due ? due + ' ready' : 'Caught up';
  const preset = (n: number) => choice.unit === 'cards' ? n + ' cards' : n === 60 ? '1 hour' : n + ' min';
</script>

<section class="surface space-y-6 rounded-2xl p-5 sm:p-7">
  <fieldset>
    <legend class="mb-3 font-semibold">Decks</legend>
    <label class="flex cursor-pointer items-center gap-3 rounded-xl p-3 hover:bg-base-200">
      <input type="checkbox" class="checkbox checkbox-primary" checked={!choice.decks.length} onclick={e => { choice.decks = []; e.currentTarget.checked = true; }}/>
      <span class="font-medium">All decks</span>
    </label>
    <div class="grid max-h-80 overflow-y-auto sm:grid-cols-2">
      {#each options as d (d.id)}
        <label class="flex min-w-0 cursor-pointer items-center gap-3 rounded-xl p-3 hover:bg-base-200">
          <input type="checkbox" class="checkbox checkbox-primary" value={d.id} bind:group={choice.decks}/>
          <span class="min-w-0 flex-1 truncate" title={d.name}>{d.name}</span>
          <span class="shrink-0 text-xs text-base-content/70">{label(d.dueCount)}</span>
        </label>
      {/each}
    </div>
  </fieldset>
  <fieldset>
    <legend class="mb-3 font-semibold">Today’s goal</legend>
    <div class="join mb-3">
      <input type="radio" name="unit" class="btn btn-sm join-item" aria-label="Time" value="minutes" bind:group={choice.unit}/>
      <input type="radio" name="unit" class="btn btn-sm join-item" aria-label="Number of cards" value="cards" bind:group={choice.unit}/>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      {#key choice.unit}
        {#each presets[choice.unit] as n}
          <input type="radio" name="goal" class="btn" aria-label={preset(n)} value={n} bind:group={choice[choice.unit]}/>
        {/each}
        <label class="input w-28">
          <input type="number" min="1" max="100" aria-label="Custom goal" bind:value={choice[choice.unit]}/>
          <span class="text-xs">{choice.unit === 'cards' ? 'cards' : 'min'}</span>
        </label>
      {/key}
    </div>
    {#if !validGoal(amount)}<p role="alert" class="mt-2 text-sm text-error">Choose 1–100.</p>
    {:else if choice.unit === 'cards'}<p class="mt-2 text-sm text-base-content/70">About {Math.ceil(amount / 4)} min</p>{/if}
  </fieldset>
  <div>
    {#if validGoal(amount)}
      <a class="btn btn-primary btn-lg w-full" href={url} onclick={() => saveChoice(owner, choice)}>
        Start studying <ArrowRight size={18}/>
      </a>
    {/if}
    <p class="mt-3 text-center text-sm text-base-content/70">
      {ready ? 'Orin picks the cards. Cards you miss come back more often.' : 'Nothing is due here. Orin will refresh cards you already know.'}
    </p>
  </div>
</section>
