<script lang="ts">
  import { onMount } from 'svelte';
  import { summarize } from '#lib/studyStats.ts';
  import { Progress } from '#lib/progress.svelte.ts';
  import { bookmark, parseBookmark, resumeURL, type Bookmark } from '#lib/library.ts';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import type { StatsResponse } from '$api/review/v1/review_pb.js';
  import { reviewClient } from '#lib/api/client.ts';
  import ExamPlan from './ExamPlan.svelte';
  import Landscape from './Landscape.svelte';
  import Arrow from '@lucide/svelte/icons/arrow-right';
  import Flame from '@lucide/svelte/icons/flame';
  import Wrench from '@lucide/svelte/icons/wrench';
  let { decks,owner }: { decks:Deck[];owner:string } = $props();
  let stats=$state.raw<StatsResponse>();
  let resume=$state.raw<Bookmark>();
  const due=$derived(decks.reduce((n,d)=>n+d.dueCount,0));
  const fresh=$derived(decks.reduce((n,d)=>n+d.newCount,0));
  const held=$derived(decks.reduce((n,d)=>n+d.heldCount,0));
  const learning=$derived(decks.reduce((n,d)=>n+d.learningCount,0));
  const picks=$derived((stats?.decks??[]).filter(d=>d.recommended>0).sort((a,b)=>b.recommended-a.recommended));
  const size=$derived(Math.min(10,picks.reduce((n,d)=>n+d.recommended,0)));
  const difficult=$derived(stats?.decks.reduce((n,d)=>n+d.difficult,0));
  const result=$derived(summarize(stats?.days ?? []));
  const goal=$derived(stats?.settings?.dailyGoal);
  const pct=$derived(Math.min(100,goal ? Math.round(100*result.today/goal) : 0));
  const week=$derived(Array.from({length:7},(_,i)=>result.daily.get(6-i)?.reviews ?? 0));
  const selected=$derived(decks.find(d=>d.id===resume?.deck));
  const sync=new Progress('study');
  onMount(()=>{
    async function refresh() {
      const payload=await sync.load();
      resume=payload===undefined?bookmark(owner):parseBookmark(payload);
    }
    void refresh();
    window.addEventListener('focus',refresh);
    return ()=>window.removeEventListener('focus',refresh);
  });
  $effect(()=>{
    decks;
    const controller=new AbortController();
    reviewClient.stats({timezone:Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'}, {signal:controller.signal, timeoutMs:15000})
      .then(s=>{if(!controller.signal.aborted) stats=s})
      .catch(()=>{if(!controller.signal.aborted) stats=undefined});
    return ()=>controller.abort();
  });
</script>

<section class="surface relative isolate grid gap-5 overflow-hidden rounded-2xl p-5 shadow-none sm:p-7 md:grid-cols-[1fr_auto] md:items-center">
  <div class="pointer-events-none absolute inset-y-0 right-72 left-0 -z-10 hidden opacity-50 [mask-image:linear-gradient(90deg,transparent_35%,black_65%,transparent)] lg:block"><Landscape/></div>
  <div>
    <div class="flex items-center gap-4">
      {#if goal}
        <div class="radial-progress shrink-0 bg-primary/10 text-primary" style="--value:{pct};--size:4.5rem;--thickness:5px" role="progressbar" aria-label="Daily progress" aria-valuenow={pct}>
          <span class="font-semibold tabular-nums text-base-content">{pct}%</span>
        </div>
      {/if}
      <div>
        <p class="mb-1 text-xs font-semibold tracking-widest text-base-content/65 uppercase">Today {#if stats}· {result.today}{goal?" / "+goal:""} reviewed{/if}</p>
        <h1 class="text-2xl font-semibold tracking-tight sm:text-3xl">{!due ? 'All caught up' : result.today ? 'Nice work today' : 'Ready to study?'}</h1>
        {#if due}<p class="text-sm text-base-content/65">{result.today ? 'Stop here or fit in another session.' : 'Even 10 minutes counts.'}</p>{/if}
      </div>
    </div>
    <details class="mt-4 text-sm">
      <summary class="cursor-pointer text-base-content/70">Queue details</summary>
      <div class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-sm">
        {#each [[fresh,'New','bg-primary'],[learning,'Learning','bg-warning'],[due-fresh-learning,'Review','bg-success']] as [n,label,color]}
          <span class="flex items-center gap-1.5"><span class="size-2 rounded-full {color}"></span><strong>{n}</strong> {label}</span>
        {/each}
      </div>
      {#if held}<p class="mt-2 text-xs text-base-content/70">{held} new {held===1?'card':'cards'} held by daily limits</p>{/if}
    </details>
    <div class="mt-4 flex flex-wrap gap-2">
      {#if resume && (!resume.deck || selected) && (resume.retrying || resume.practice || (selected?.dueCount ?? due))}
        <a class="btn btn-primary" href={resumeURL(resume)}>{resume.retrying?'Retry '+resume.ids.length+' missed':'Resume · '+resume.completed+' done'} <Arrow size={15}/></a>
        <a class="btn btn-ghost" href="/review">Other sessions</a>
      {:else if due}<a class="btn btn-primary px-5" href="/review">Start studying <Arrow size={17}/></a>
      {:else}<a class="btn btn-soft btn-primary" href="/review">Practice <Arrow size={15}/></a>{/if}
    </div>
  </div>
  <div class="border-base-300 max-md:border-t max-md:pt-4 md:min-w-64 md:border-l md:pl-8">
    <a class="block text-sm" href="/stats">
      {#if stats}
        <div class="flex items-center justify-between gap-4">
          <span class="flex items-center gap-1 font-semibold"><Flame size={16} class="text-orange-500"/> {result.streak}-day streak</span>
          <span class="hidden text-xs text-base-content/60 sm:block">Last 7 days</span>
        </div>
        <div class="mt-3 hidden justify-between gap-3 sm:flex">
          {#each week as count,i}
            {const date = $derived(new Date(Date.parse(stats.today)-(6-i)*86400000).toLocaleDateString(undefined,{weekday:'short',timeZone:'UTC'}))}
            <span class="flex flex-col items-center justify-end gap-1 text-xs text-base-content/70" title="{date} · {count} reviews">
              <span class="w-4 rounded-md {count ? i===6?'bg-primary':'bg-primary/40':'bg-base-300'}" style:height={4+count/Math.max(...week,1)*40+'px'}></span>
              {date.slice(0,1)}
            </span>
          {/each}
        </div>
      {:else}View study stats →{/if}
    </a>
    {#if difficult}
      <a class="mt-3 flex items-center gap-2 text-sm font-medium text-primary hover:underline" href="/browse?filter=difficult"><Wrench size={14}/> Rescue difficult cards · {difficult} <Arrow size={14}/></a>
    {/if}
  </div>
</section>

{#if stats && decks.length}<ExamPlan {stats} {decks}/>{/if}

{#if size}
  <section class="surface mt-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl p-4 shadow-none sm:px-7">
    <div class="min-w-0 flex-1 basis-64">
      <h2 class="font-semibold">Coach picks</h2>
      <p class="mt-1 text-sm text-base-content/70">You rated these cards Again or Hard recently. Practice leaves your schedule unchanged.</p>
      <div class="mt-2 flex flex-wrap gap-2">
        {#each picks.slice(0,4) as pick}
          {const deck=$derived(decks.find(d=>d.id===pick.id))}
          <span class="max-w-full truncate rounded-full bg-base-200 px-2.5 py-1 text-xs" title={deck?.topics}>{pick.name} · {pick.recommended}{deck?.topics?' · '+deck.topics:''}</span>
        {/each}
        {#if picks.length>4}<span class="text-sm">+{picks.length-4} more</span>{/if}
      </div>
    </div>
    <a class="btn btn-soft btn-primary" href="/review?session=custom&focus=coach&cards={size}">Practice {size} <Arrow size={16}/></a>
  </section>
{/if}
