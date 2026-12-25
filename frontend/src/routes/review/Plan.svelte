<script lang="ts">
  import { onMount } from 'svelte';
  import { reviewClient } from '#lib/api/client.ts';
  import type { StudyPlanResponse } from '$api/review/v1/review_pb.js';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { topics } from '#lib/library.ts';
  import Sliders from '@lucide/svelte/icons/sliders-horizontal';

  let { decks }: { decks: Deck[] } = $props();
  const options = $derived([...new Set(decks.flatMap(d => topics(d.topics)))].sort());
  let focus = $state('');
  let topic = $state('');
  let unit = $state('cards');
  let amount = $state(20);
  let dailyGoal = $state(0);
  let retention = $state(90);
  let fsrs = $state(false);
  let today = $state(0);
  let loaded = $state(false);
  let saving = $state(false);
  let open = $state(false);
  let message = $state('');
  let preview = $state.raw<StudyPlanResponse>();
  let failed = $state(false);
  const url = $derived('/review?' + new URLSearchParams({ session:'custom', focus, topic, [unit]: String(amount) }));

  async function load() {
    try {
      const stats = await reviewClient.stats({timezone:Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'});
      today = stats.days.filter(r => !r.daysAgo).reduce((n,r) => n+r.reviews,0);
      if (stats.settings) ({ dailyGoal, retention, fsrs } = stats.settings);
      message = '';
      loaded = true;
    } catch { message = 'Could not load study settings.'; }
  }
  onMount(() => { void load(); });

  $effect(() => {
    if (!loaded || !open) return;
    const settings = { retention, dailyGoal:0, fsrs:true };
    const controller = new AbortController();
    preview = undefined;
    failed = false;
    const timer = setTimeout(async () => {
      try {
        const res = await reviewClient.studyPlan({settings}, {signal: controller.signal});
        if (!controller.signal.aborted) preview = res;
      } catch { if (!controller.signal.aborted) failed = true; }
    }, 250);
    return () => { clearTimeout(timer); controller.abort(); };
  });

  async function save() {
    saving = true;
    try {
      await reviewClient.studyPlan({settings:{fsrs,retention,dailyGoal},save:true});
      message = 'Settings saved.';
    } catch { message = 'Could not save your settings. Try again.'; }
    finally { saving = false; }
  }
</script>

<section class="surface rounded-2xl p-4 sm:p-5">
  <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
    <h2 class="font-semibold">Custom session</h2>
    <button class="btn btn-ghost btn-sm" aria-expanded={open} onclick={() => open = !open}>
      <Sliders size={15}/> {loaded && dailyGoal ? today+' / '+dailyGoal+' today' : 'Goal & scheduling'}
    </button>
  </div>
  {#if open && loaded}
    <form class="mb-5 rounded-xl bg-base-200 p-4 text-sm" oninput={() => message = ''} onsubmit={e => {e.preventDefault(); void save()}}>
      <fieldset disabled={saving} class="grid gap-4 sm:grid-cols-2">
        <label>Daily review goal
          <input type="number" required min="0" max="1000" class="input mt-1 w-full" bind:value={dailyGoal}/>
          <span class="text-xs opacity-70">Set to 0 to turn off</span>
        </label>
        <label>Scheduler
          <select class="select mt-1 w-full" bind:value={fsrs}>
            <option value={false}>Classic</option>
            <option value={true}>FSRS · recall history</option>
          </select>
        </label>
        <label class="sm:col-span-2">FSRS target retention · {retention}%
          <input class="range range-primary range-xs mt-2 w-full" type="range" min="75" max="97" bind:value={retention}/>
        </label>
      </fieldset>
      {#if preview?.sample}
        <p class="mt-4">If you rate the next {preview.sample} due {preview.sample===1?'card':'cards'} Good today, how many come back?</p>
        <table class="table table-sm mb-2 text-right">
          <thead><tr><th></th><th>Within 7 days</th><th>Within 30 days</th></tr></thead>
          <tbody>
            <tr class={!fsrs?'font-bold text-primary':''}><th class="text-left">Classic</th><td>{preview.classicWeek}</td><td>{preview.classicMonth}</td></tr>
            <tr class={fsrs?'font-bold text-primary':''}><th class="text-left">FSRS</th><td>{preview.fsrsWeek}</td><td>{preview.fsrsMonth}</td></tr>
          </tbody>
        </table>
      {:else}
        <p class="my-3">{failed?'Preview unavailable.':preview?'No due cards to compare.':'Comparing schedules…'}</p>
      {/if}
      <p class="text-xs text-base-content/75">Changes apply to future ratings. Switch back anytime. FSRS starts fresh for cards with no recorded reviews.</p>
      <button class="btn btn-primary btn-sm mt-4" disabled={saving}>{saving?'Saving…':'Save settings'}</button>
    </form>
  {/if}
  {#if message}<p class="mb-3 text-sm" role="status">{message} {#if !loaded}<button class="link" onclick={load}>Retry</button>{/if}</p>{/if}
  <div class="flex flex-wrap gap-2">
    <select aria-label="Session focus" class="select min-w-40 flex-1" bind:value={focus}>
      <option value="">Due now</option>
      <option value="coach">Coach picks</option>
      <option value="weak">Weak cards</option>
      <option value="recent">Recent mistakes</option>
    </select>
    {#if options.length}
      <select aria-label="Topic" class="select min-w-32 flex-1" bind:value={topic}>
        <option value="">All topics</option>
        {#each options as name}<option>{name}</option>{/each}
      </select>
    {/if}
    <div class="join">
      <input aria-label="Session length" class="input join-item w-20" type="number" min="1" max="100" bind:value={amount}/>
      <select class="select join-item w-28" aria-label="Session unit" bind:value={unit}>
        <option value="cards">cards</option><option value="minutes">minutes</option>
      </select>
    </div>
    {#if Number.isInteger(amount) && amount >= 1 && amount <= 100}
      <a class="btn btn-soft btn-primary grow sm:grow-0" href={url}>{focus?'Practice':'Start'}</a>
    {:else}<p role="alert" class="text-sm text-error">Choose 1–100.</p>{/if}
  </div>
  <p class="mt-3 text-xs leading-relaxed text-base-content/70">
    {#if focus}{focus==='coach'?'Recent Again and Hard ratings, weighted by recency.':focus==='weak'?'Missed at least twice.':'Missed in the last 7 days.'} Practice leaves scheduling unchanged.{/if}
    {unit==='cards' && amount>0?'About '+Math.ceil(amount/4)+' min at 15 seconds per card.':'Finish the current card when time runs out.'}
  </p>
</section>
