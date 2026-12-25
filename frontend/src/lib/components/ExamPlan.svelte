<script lang="ts">
  import { onMount } from 'svelte';
  import Calendar from '@lucide/svelte/icons/calendar-days';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import type { StatsResponse } from '$api/review/v1/review_pb.js';
  import { Progress } from '#lib/progress.svelte.ts';
  import { pace } from '#lib/exam.ts';

  let { decks,stats }:{decks:Deck[];stats:StatsResponse}=$props();
  const sync=new Progress('exam');
  let plan=$state<{deck:string;date:string}>();
  let loaded=$state(false);
  let dialog:HTMLDialogElement;
  let id=$state('');
  let date=$state('');
  const deck=$derived(decks.find(d=>d.id===plan?.deck));
  const load=$derived(plan && deck && pace(deck,stats.days.filter(d=>d.deckId===deck.id),stats.today,plan.date));
  const forecast=$derived(stats.decks.find(d=>d.id===deck?.id)?.forecast ?? []);
  onMount(()=>{
    void sync.load().then(payload=>{
      const saved=JSON.parse(payload||'null');
      if(typeof saved?.deck==='string' && typeof saved.date==='string' && /^\d{4}-\d{2}-\d{2}$/.test(saved.date) && Number.isFinite(Date.parse(saved.date))) plan=saved;
      loaded=true;
    });
  });
  function edit(){
    id=deck?.id??decks[0]?.id;
    date=plan?.date??'';
    dialog.showModal();
  }
  function save(remove=false){
    plan=remove?undefined:{deck:id,date};
    sync.save(plan?JSON.stringify(plan):'',0);
    dialog.close();
  }
</script>

{#if loaded}
  <section class="mt-4 text-sm">
    {#if sync.warning}
      <p class="rounded-xl bg-base-200 p-3" role="alert">
        Exam plan · {sync.warning}
        <button class="link ml-1" onclick={()=>location.reload()}>Reload saved plan</button>
      </p>
    {:else if plan && deck && load}
      <div class="surface space-y-3 rounded-2xl p-4 shadow-none sm:px-7">
        <div class="flex items-center justify-between gap-2">
          <h2 class="truncate text-base font-semibold">Exam plan · {deck.name}</h2>
          <button class="btn btn-ghost btn-sm" onclick={edit}>Edit plan</button>
        </div>
        <p class="text-base-content/70">{new Date(plan.date).toLocaleDateString(undefined,{month:'long',day:'numeric',year:'numeric',timeZone:'UTC'})} · {load.remaining<0?'Exam date passed':load.remaining===0?'Today':load.remaining===1?'Tomorrow':load.remaining+' days left'}</p>
        {#if load.remaining>=0}
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <p class="font-semibold">{load.count ? load.reviews+' reviews + '+load.fresh+' new · about '+load.minutes+' min' : 'Today’s available work is done'}</p>
              <p class="mt-1 text-xs text-base-content/70">{load.done} of {load.daily} new studied today · {load.unseen} unseen</p>
            </div>
            {#if load.count}
              <a class="btn btn-sm btn-primary" href={'/review?session=custom&deck='+deck.id+'&cards='+Math.min(100,load.count)}>Study {Math.min(100,load.count)}</a>
            {/if}
          </div>
          {#if load.blocked}<p role="status">The daily limit holds back too many new cards for this date. Check the deck’s daily limit or change the date.</p>{/if}
          <details class="text-xs text-base-content/75">
            <summary class="cursor-pointer">How this plan works</summary>
            <p class="mt-2">Review due cards first. Spread new cards across the days before the exam. Time allows 15 seconds per card plus extra practice based on this week’s misses. The schedule updates as you rate.</p>
            <p class="mt-1">Already scheduled for the next six days · {forecast.slice(1).join(' · ')}</p>
          </details>
        {/if}
      </div>
    {:else}
      <button class="btn btn-ghost btn-sm" onclick={edit}><Calendar size={16}/> {plan?'Plan deck unavailable · Change deck':'Plan for an exam'}</button>
    {/if}
  </section>
{/if}
<dialog class="modal" bind:this={dialog} aria-label="Exam plan">
  <form class="modal-box space-y-4" onsubmit={e=>{e.preventDefault();save()}}>
    <h2 class="text-xl font-semibold">Plan for an exam</h2>
    <p class="text-sm text-base-content/70">Set a target date for one deck. Your schedule and daily limits stay in place.</p>
    <label class="block">Study deck
      <select class="select mt-1 w-full" bind:value={id} required>{#each decks as d}<option value={d.id}>{d.name}</option>{/each}</select>
    </label>
    <label class="block">Exam date<input class="input mt-1 w-full" type="date" min={stats.today} bind:value={date} required/></label>
    <div class="flex flex-wrap justify-end gap-2">
      {#if plan}<button type="button" class="btn btn-ghost mr-auto text-error" onclick={()=>save(true)}>Remove</button>{/if}
      <button type="button" class="btn btn-ghost" onclick={()=>dialog.close()}>Cancel</button>
      <button class="btn btn-primary">Save plan</button>
    </div>
  </form>
</dialog>
