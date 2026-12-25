<script lang="ts">
  import { onMount } from 'svelte';
  import { reviewClient } from '#lib/api/client.ts';
  import { recall, summarize } from '#lib/studyStats.ts';
  import type { StatsResponse } from '$api/review/v1/review_pb.js';
  import Arrow from '@lucide/svelte/icons/arrow-right';
  import Chart from '@lucide/svelte/icons/chart-column';
  import Calendar from '@lucide/svelte/icons/calendar-days';

  const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
  let stats = $state.raw<StatsResponse>();
  let failed = $state(false);
  let deck = $state('');
  let selected = $state(0);
  let metric = $state('Reviews');
  async function load() {
    failed = false;
    try { stats = await reviewClient.stats({timezone},{timeoutMs:15000}); }
    catch { failed = true; }
  }
  onMount(() => {void load();});
  const decks = $derived((stats?.decks ?? []).filter(d=>!deck || deck===d.id));
  const result = $derived(summarize((stats?.days ?? []).filter(d=>!deck || deck===d.deckId)));
  const rows = $derived(decks.map(d=>({...d,...summarize(stats?.days.filter(day=>day.deckId===d.id) ?? [])})).sort((a,b)=>b.due-a.due || b.difficult-a.difficult));
  const forecast = $derived(Array.from({length:7},(_,i)=>decks.reduce((n,d)=>n+d.forecast[i],0)));
  const due = $derived(decks.reduce((n,d)=>n+d.due,0));
  const difficult = $derived(decks.reduce((n,d)=>n+d.difficult,0));
  const today = $derived(Date.parse(stats?.today ?? '1970-01-01'));
  const offset = $derived((new Date(today).getUTCDay()+6)%7);
  const date = (delta:number,options:Intl.DateTimeFormatOptions) => new Date(today+delta*86400000).toLocaleDateString(undefined,{...options,timeZone:'UTC'});
  const selectedDay = $derived(result.daily.get(selected));
  function navigate(e:KeyboardEvent, ago:number) {
    const delta:Record<string,number> = { ArrowRight:-7, ArrowLeft:7, ArrowUp:1, ArrowDown:-1 };
    if (!delta[e.key]) return;
    e.preventDefault();
    document.getElementById('day-'+(ago+delta[e.key]))?.focus();
  }
  function color(day:number) {
    const value = result.daily.get(day);
    if (!value) return 'var(--color-base-200)';
    const intensity = metric==='Reviews' ? Math.min(1,Math.log2(value.reviews+1)/6) : 1-value.missed/value.reviews;
    return 'color-mix(in oklab, var(--color-primary) '+ (25+75*intensity)+'%,var(--color-base-100))';
  }
</script>

<svelte:head><title>Study stats | Orin</title></svelte:head>
<div class="space-y-5">
  <header class="flex flex-wrap items-center justify-between gap-3">
    <h1 class="text-3xl font-semibold tracking-tight">Study stats</h1>
    <select aria-label="Deck" bind:value={deck} class="select w-56 max-w-full" onchange={()=>selected=0}>
      <option value="">All decks</option>
      {#each stats?.decks ?? [] as d}<option value={d.id}>{d.name}</option>{/each}
    </select>
  </header>
  {#if failed}
    <p class="alert" role="alert">Stats unavailable.<button class="btn btn-sm" onclick={load}>Retry</button></p>
  {:else if !stats}
    <span class="loading loading-spinner" aria-label="Loading stats"></span>
  {:else}
    <section class="surface grid grid-cols-2 gap-5 rounded-2xl p-5 shadow-none sm:grid-cols-4 sm:p-6">
      {#each [['Reviews today',result.today],['Current streak',result.streak+(result.streak===1?' day':' days')],['Recall · 30 days',result.retention],['Due now',due]] as [label,value]}
        <div><p class="text-sm text-base-content/70">{label}</p><p class="mt-1 text-2xl font-semibold tabular-nums sm:text-3xl">{value}</p></div>
      {/each}
    </section>
    <div class="grid gap-5 lg:grid-cols-[1.3fr_1fr]">
      <section class="surface min-w-0 rounded-2xl p-4 shadow-none sm:p-6">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 class="flex items-center gap-2 font-semibold"><Calendar size={18} class="text-primary"/>Study activity</h2>
          <div class="rounded-lg bg-base-200 p-1">{#each ['Reviews','Recall'] as option}
            <button class="rounded-md px-2 py-1 text-xs font-medium aria-pressed:bg-base-100 aria-pressed:shadow-sm" aria-pressed={metric===option} onclick={()=>metric=option}>{option}</button>
          {/each}</div>
        </div>
        <div class="mt-5 grid grid-cols-[auto_1fr] gap-2">
          <div class="grid grid-rows-7 items-center text-[11px] text-base-content/60">{#each ['Mon','','Wed','','Fri','','Sun'] as day}<span>{day}</span>{/each}</div>
          <div class="grid grid-flow-col grid-cols-16 grid-rows-7 gap-[3px]">
            {#each Array(112) as _, i}
              {const ago = $derived(105+offset-i)}
              {const point = $derived(result.daily.get(ago))}
              {#if ago >= 0}
                <button class="h-5 rounded-[3px] hover:outline aria-pressed:outline aria-pressed:outline-offset-1 aria-pressed:outline-primary"
                  id="day-{ago}" tabindex={selected===ago?0:-1} onkeydown={e=>navigate(e,ago)}
                  style:background={color(ago)} aria-pressed={selected===ago}
                  aria-label={date(-ago,{month:'short',day:'numeric'})+', '+(point?.reviews ?? 0)+' reviews'}
                  onclick={()=>selected=ago} onfocus={()=>selected=ago}></button>
              {/if}
            {/each}
          </div>
        </div>
        <div class="mt-4 flex flex-wrap items-center justify-between gap-2 text-xs text-base-content/75">
          <span aria-live="polite">{date(-selected,{month:'short',day:'numeric'})} · {selectedDay ? selectedDay.reviews+' reviews · '+recall(selectedDay.reviews,selectedDay.missed)+' recall' : 'No recorded reviews'}</span>
          <span class="flex items-center gap-1">{metric==='Recall'?'0%':'Fewer'} {#each [25,50,75,100] as n}<span class="size-3 rounded-sm bg-primary" style:opacity={n/100}></span>{/each} {metric==='Recall'?'100%':'More'}</span>
        </div>
      </section>
      <section class="surface flex min-w-0 flex-col rounded-2xl p-4 shadow-none sm:p-6">
        <h2 class="flex items-center gap-2 font-semibold"><Chart size={18} class="text-primary"/>Next seven days</h2>
        <p class="mt-1 text-sm text-base-content/70">{forecast.reduce((n,v)=>n+v,0)} cards scheduled</p>
        <div class="my-4 grid flex-1 grid-cols-7 items-end gap-1 text-center text-xs tabular-nums">
          {#each forecast as value,i}
            <div class="flex flex-col items-center gap-2">
              <strong>{value}</strong>
              <div class="w-3/5 max-w-9 rounded-t-md {value ? (i===0 ? 'bg-primary' : 'bg-primary/45') : 'bg-base-300'}" style:height={(3+115*value/Math.max(1,...forecast))+'px'}></div>
              <span>{i===0?'Today':date(i,{weekday:'short'})}</span>
            </div>
          {/each}
        </div>
        <p class="text-xs text-base-content/65">Today includes overdue cards. Ratings can change future dates.</p>
      </section>
    </div>
    <div class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-primary/20 bg-primary/5 p-4 sm:px-6">
      <div class="min-w-0 [overflow-wrap:anywhere]">
        <p class="font-semibold">{due ? 'Start with '+rows[0].name : difficult ? 'Revisit difficult cards' : 'You’re caught up'}</p>
        <p class="mt-1 text-sm text-base-content/75">{due ? rows[0].due+' due in this deck. ' : ''}{difficult ? difficult+' cards with at least two lapses.' : !result.total ? 'Rate cards to build your study history.' : result.total+' reviews recorded in the last 30 days.'}</p>
      </div>
      {#if due}<a class="btn btn-primary" href="/review?deck={rows[0].id}">Study <Arrow size={16}/></a>
      {:else if difficult}<a class="btn btn-soft btn-primary" href="/browse?filter=difficult&deck={deck}">Review difficult cards <Arrow size={16}/></a>
      {:else}<a class="btn btn-soft btn-primary" href="/browse?deck={deck}">Browse cards <Arrow size={16}/></a>{/if}
    </div>
    <section class="surface overflow-x-auto rounded-2xl shadow-none">
      <h2 class="px-5 pt-4 font-semibold">Decks · last 30 days</h2>
      <table class="table text-right tabular-nums">
        <thead><tr><th class="text-left">Deck</th><th>Reviews</th><th>Recall</th><th>Difficult</th><th>Due</th></tr></thead>
        <tbody>
          {#each rows as d}
            <tr><td class="text-left"><a class="font-medium hover:underline [overflow-wrap:anywhere]" href="/decks/{d.id}">{d.name}</a></td><td>{d.total}</td><td>{d.retention}</td><td>{#if d.difficult}<a class="link" href="/browse?filter=difficult&deck={d.id}">{d.difficult}</a>{:else}0{/if}</td><td>{d.due}</td></tr>
          {:else}<tr><td colspan="5" class="text-left">Add a deck to start tracking reviews.</td></tr>{/each}
        </tbody>
      </table>
    </section>
    <p class="text-xs leading-relaxed text-base-content/70">Recall is the share of ratings above Again. Practice and undone ratings are excluded. Days follow {timezone}.
      {#if decks.some(d=>d.missingHistory)} Some cards have prior study progress without review logs. Earlier activity may be incomplete.{/if}</p>
  {/if}
</div>
