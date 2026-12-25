<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { goto } from '$app/navigation';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { agentClient } from '#lib/api/client.ts';
  import type { Job, Model } from '$api/agent/v1/agent_pb.js';
  import { isActive, refreshJobs } from '#lib/agent.svelte.ts';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import Trash from '@lucide/svelte/icons/trash';
  import PlanReview from './PlanReview.svelte';
  import Composer from './Composer.svelte';
  import Draft from './Draft.svelte';

  let { id, model, onjob, onedit }: { id:string; model:Model|null; onjob?:(id:string)=>void; onedit?:(id:string,front:string,back:string)=>void } = $props();
  const ready = $derived(model?.status === 'ready');
  let job = $state.raw<Job | null>(null);
  const reviewing = $derived(job && (job.audit || job.cards.length > 0 || (isActive(job) && job.step === 'Writing cards')));
  function reviewed(result: Job) {
    if (!mounted) return;
    if (!busy && (!job || job.reviewVersion < result.reviewVersion)) {
      revision++;
      clearTimeout(timer);
      if (onedit && job) {
        const previous=job;
        result.cards.forEach((card,i)=>{
          if (!card.noteId) return;
          if (card.decision==='approved') onedit?.(card.noteId,card.front,card.back);
          else if (previous.cards[i]?.decision==='approved') onedit?.(card.noteId,card.originalFront,card.originalBack);
        });
      }
      job = result;
      if (isActive(result)) timer = setTimeout(update, 1000);
    }
    void refreshJobs();
  }
  let busy = $state(false);
  let error = $state('');
  let conversationOpen = $state(false);
  let confirmDelete = $state(false);
  let timer: ReturnType<typeof setTimeout>;
  const lastReply = $derived(job?.turns.at(-1)?.reply);
  function latest(el: HTMLElement) {
    if (conversationOpen || !reviewing || lastReply) void tick().then(() => el.scrollTop = el.scrollHeight);
  }
  let mounted = false;
  let revision = 0;

  async function update(action: 'load' | 'cancel' | 'retry' | 'delete' = 'load') {
    const current = ++revision;
    clearTimeout(timer);
    busy = action !== 'load';
    try {
      if (action === 'delete') {
        await agentClient.deleteJob({ id });
        try { sessionStorage.removeItem('draft-' + id); } catch { /* Storage may be disabled. */ }
        void refreshJobs();
        if (mounted) await goto('/agent');
        return;
      }
      const result = action === 'cancel' ? await agentClient.cancelJob({ id })
        : action === 'retry' ? await agentClient.retryJob({ id }) : await agentClient.getJob({ id }, { timeoutMs: 10000 });
      if (!mounted || current !== revision) return;
      error = '';
      if (action !== 'load' || job?.status !== result.status) void refreshJobs();
      job = result;
      if (isActive(result)) timer = setTimeout(update, result.step === 'Writing cards' ? 1000 : 2500);
    } catch (e) {
      if (!mounted || current !== revision) return;
      error = e instanceof ConnectError ? e.rawMessage : 'Could not load this job.';
      if ((!job || isActive(job)) && !(e instanceof ConnectError && e.code === Code.NotFound)) {
        timer = setTimeout(update, 5000);
      }
    } finally {
      if (current === revision) busy = false;
    }
  }
  onMount(() => {
    mounted = true;
    void update();
    return () => { mounted = false; clearTimeout(timer); };
  });
</script>

<section class={["surface space-y-5 rounded-2xl p-4 shadow-none sm:p-6", { reviewing }]}>
  {#if error}
    <div role="alert" class="alert alert-error">{error}<button class="btn btn-sm" onclick={() => update()}>Refresh</button></div>
  {:else if !job}
    <span class="loading loading-spinner" aria-label="Loading draft"></span>
  {/if}
  {#if job}
    <article class="min-w-0 space-y-3 lg:space-y-4">
    <div>
      <p class="mb-1 text-xs lg:mb-2 font-semibold tracking-widest text-base-content/65 uppercase">{job.status === 'ready' ? (job.reviewed ? 'Reviewed' : 'Review draft') : job.status}</p>
      <h2 class="text-xl font-semibold lg:text-2xl tracking-tight [overflow-wrap:anywhere]">{job.title}</h2>
      {#if job.destinationName}
        <p class="mt-1 text-sm text-primary [overflow-wrap:anywhere]"><a class="hover:underline" target={onjob?"_blank":undefined} href="/decks/{job.destination}">Open {job.destinationName} ↗</a></p>
      {/if}
    </div>
    {#if job.turns.length}
      {#if reviewing}
        <button class="flex items-center gap-1 py-1 text-sm font-medium lg:hidden" aria-expanded={conversationOpen}
          aria-controls="conversation" onclick={() => conversationOpen = !conversationOpen}>
          Conversation <ChevronDown size={14} class={conversationOpen ? 'rotate-180' : ''}/>
        </button>
      {/if}
      <div id="conversation" class={['max-h-80 space-y-3 overflow-y-auto text-sm leading-relaxed [overflow-wrap:anywhere]', { 'max-lg:hidden':reviewing && !conversationOpen }]} {@attach latest}>
        {#each job.turns as turn}
          <div class="ml-auto w-fit max-w-[90%] rounded-2xl rounded-br-sm bg-primary/10 px-4 py-2.5 whitespace-pre-wrap" dir="auto">{turn.request}</div>
          {#if turn.reply}<p dir="auto" class="whitespace-pre-wrap">{turn.reply}</p>{/if}
          {#if turn.jobId !== job.id}
            <a target={onjob?"_blank":undefined} href="/agent?job={turn.jobId}" class="inline-block text-xs font-medium text-primary hover:underline">View earlier draft</a>
          {/if}
        {/each}
      </div>
    {/if}
    {#if job.query}<p class="text-xs text-base-content/65 [overflow-wrap:anywhere]">Web query · {job.query}</p>{/if}
    {#if job.notice}<p class="rounded-xl bg-base-200 p-3 text-sm" role="status">{job.notice}</p>{/if}
    {#if job.outline.length && job.status!=='planned'}
      <details class="text-sm"><summary class="cursor-pointer font-semibold">Approved plan · {job.outline.length} topics</summary>
        <ol class="mt-2 list-decimal space-y-1 pl-6">{#each job.outline as topic}<li>{topic}</li>{/each}</ol>
      </details>
    {/if}
    {#if job.status==='planned'}
      <PlanReview {job} done={()=>{void refreshJobs();void update()}}/>
    {:else if isActive(job)}
      <div class="rounded-xl bg-base-200 p-3 lg:p-4" role="status">
        <div class="flex items-center justify-between gap-3 text-sm font-medium">
          <span class="min-w-0 [overflow-wrap:anywhere]">{job.step}</span>
          <span class="shrink-0 tabular-nums">{reviewing && !job.audit ? job.cards.length : job.completed} / {reviewing && !job.audit ? job.target : job.total}</span>
        </div>
        <progress class="progress progress-primary mt-2 h-1.5" value={reviewing && !job.audit ? job.cards.length : job.completed} max={reviewing && !job.audit ? job.target : job.total} aria-label={reviewing && !job.audit ? 'Cards drafted' : 'Completed steps'}></progress>
        <p class="mt-3 hidden text-sm text-base-content/70 lg:block">Orin saves progress automatically. You can leave and return from Conversations.</p>
      </div>
      <button class="btn btn-soft btn-sm lg:btn-md" disabled={busy} onclick={() => update('cancel')}>Cancel generation</button>
    {:else if job.status === 'published'}
      {#if job.deckId}
        <a class="btn btn-primary" href="/decks/{job.deckId}">Open deck <ArrowRight size={16} /></a>
      {:else}<p>This deck was deleted.</p>{/if}
    {:else if job.status !== 'ready'}
      {#if job.error.startsWith('No usable web results') && !job.turns.length}
        <p class="text-sm" role="status">Search didn’t find useful results. Send your request again below. You can choose an existing deck and continue without web search.</p>
        <Composer {model} initial={job.title}/>
      {:else}
        <p class="text-sm" role="status">{job.error || 'Generation cancelled.'} {job.completed} of {job.total} steps saved.</p>
        <button class="btn btn-primary" disabled={busy || !ready} onclick={() => update('retry')}>Resume from saved step</button>
      {/if}
    {/if}
    {#if job.findings.length}
      <details class="rounded-xl border border-base-300 p-3 text-sm" open>
        <summary class="cursor-pointer font-semibold">Check manually ({job.findings.length})</summary>
        <ul class="mt-2 max-h-60 space-y-2 overflow-auto text-base-content/80 [overflow-wrap:anywhere]">
          {#each job.findings as finding}<li dir="auto">{finding}</li>{/each}
        </ul>
        <a class="link mt-3 inline-block text-primary" href="/browse?deck={job.destination}">Inspect deck notes</a>
      </details>
    {/if}
    {#if job.sources.length}
      <details class="rounded-xl text-sm lg:border lg:border-base-300 lg:p-4">
        <summary class="cursor-pointer font-semibold">Sources and summaries ({job.sources.length})</summary>
        {#each job.sources as source, i}
          <div class="mt-4 [overflow-wrap:anywhere]">
            <strong>{i + 1}. </strong>
            {#if source.url}
              <a class="link font-medium" href={source.url} target="_blank" rel="noopener noreferrer">{source.name || source.url}</a>
            {:else}<strong>{source.name}</strong>{/if}
            <p class="mt-1 whitespace-pre-wrap text-base-content/75">{source.summary}</p>
          </div>
        {/each}
      </details>
    {/if}
    </article>
    {#if reviewing || job.status === 'ready' || job.step === 'Writing cards' || (job.status === 'published' && job.deckId)}
      <Draft {onjob} {job} {model} {reviewed} reload={() => update()} />
    {/if}
    {#if !onjob && !isActive(job)}
      <div class="border-t border-base-300 pt-3">
        {#if confirmDelete}
          <p class="mb-2 text-sm">Delete this draft? Cards already saved to a deck will stay. You’ll lose the option to reverse those decisions here.</p>
          <button class="btn btn-error btn-sm" disabled={busy} onclick={() => update('delete')}>Delete job</button>
          <button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => confirmDelete = false}>Keep</button>
        {:else}
          <button class="btn btn-ghost btn-sm" onclick={() => confirmDelete = true}><Trash size={15} /> Delete job</button>
        {/if}
      </div>
    {/if}
  {/if}
</section>

<style>
  @media (min-width: 1024px) {
    .reviewing {
      display: grid;
      grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
      grid-template-rows: auto auto 1fr;
      column-gap: 2rem;
    }
    .reviewing :global(.proposal) {
      grid-area: 1 / 2 / 4 / 3;
      align-self: start;
      margin-bottom: 0;
    }
  }
</style>
