<script lang="ts">
  import { tick, untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { ConnectError } from '@connectrpc/connect';
  import { agentClient } from '#lib/api/client.ts';
  import { isActive, refreshJobs } from '#lib/agent.svelte.ts';
  import Check from '@lucide/svelte/icons/check';
  import X from '@lucide/svelte/icons/x';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import type { Job, Model, DraftCard } from '$api/agent/v1/agent_pb.js';

  let { job, model }: { job: Job; model: Model | null } = $props();
  const key = untrack(() => 'draft-' + job.id);
  const ready = $derived(job.status === 'ready');
  const editable = (c: DraftCard) => ({ front:c.front, back:c.back, keep:null as boolean | null });

  function initial() {
    const draft = { title: job.title, cards: job.cards.map(editable) };
    try {
      const saved = JSON.parse(sessionStorage.getItem(key) ?? 'null') as typeof draft | null;
      if (saved && saved.cards.length <= draft.cards.length) {
        draft.title = saved.title;
        draft.cards.splice(0, saved.cards.length, ...saved.cards);
      }
    } catch { /* Storage may be disabled. */ }
    return draft;
  }
  let draft = $state(untrack(initial));
  let expanded = $state(-1);
  let list: HTMLDivElement;
  // Workers only append validated cards. Preserve edits and decisions on earlier rows.
  $effect.pre(() => {
    const cards = job.cards;
    const count = untrack(() => draft.cards.length);
    if (cards.length <= count) return;
    const follow = list && expanded < 0 && list.scrollHeight - list.scrollTop - list.clientHeight < 16;
    draft.cards.push(...cards.slice(count).map(editable));
    if (follow) void tick().then(() => list?.scrollTo(0, list.scrollHeight));
  });
  let saving = $state(false);
  let refining = $state(false);
  let request = $state('');
  let refineError = $state('');
  let error = $state('');
  let storageWarning = $state(false);
  const selected = $derived(draft.cards.filter(c => c.keep));
  const rejected = $derived(draft.cards.filter(c => c.keep === false).length);
  const revision = $derived(selected.length ? selected : draft.cards.filter(c => c.keep !== false));
  const canRefine = $derived(ready && !!request.trim() && !saving && !refining && model?.status === 'ready'
    && revision.length > 0 && revision.every(c => c.front.trim() && c.back.trim()));
  const invalid = $derived(selected.some(c => !c.front.trim() || !c.back.trim()));
  const duplicate = $derived(new Set(selected.map(c => c.front.trim().toLowerCase().replace(/\s+/g,' '))).size < selected.length);
  $effect(() => {
    if (saving) return;
    try { sessionStorage.setItem(key,JSON.stringify(draft)); } catch { storageWarning = true; }
  });

  async function refine(event: SubmitEvent) {
    event.preventDefault();
    if (!canRefine || !model) return;
    refining = true;
    refineError = '';
    try {
      const result = await agentClient.createJob({
        prompt: request.trim(), parentId: job.id, model: model.name, endpoint: model.endpoint,
        previous: revision.map(({front,back}) => ({front,back})),
      });
      void refreshJobs();
      await goto('/agent?job=' + result.id);
    } catch (e) {
      refineError = e instanceof ConnectError ? e.rawMessage : 'Could not start a revision. Check history before retrying.';
    } finally { refining = false; }
  }

  async function publish(event: SubmitEvent) {
    event.preventDefault();
    if (!ready || saving || refining || invalid || duplicate || !selected.length || !draft.title.trim()) return;
    saving = true;
    error = '';
    try {
      const result = await agentClient.publishJob({ id:job.id, title:draft.title, cards:draft.cards.flatMap((c,i) => c.keep ? [{front:c.front,back:c.back,source:job.cards[i].source,noteId:job.cards[i].noteId}] : []) });
      try { sessionStorage.removeItem(key); } catch { /* Storage may be disabled. */ }
      void refreshJobs();
      await goto('/decks/' + result.deckId);
    } catch (e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not confirm the save. Retry to open your deck.';
      saving = false;
    }
  }
</script>

<form class="proposal min-w-0 space-y-3" onsubmit={publish}>
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h3 class="font-semibold">Proposed cards <span class="ml-1 text-sm font-normal text-base-content/65 tabular-nums">{draft.cards.length}{isActive(job) ? ' / ' + job.target : ''}</span></h3>
    {#if draft.cards.length}
      <div class="flex gap-1">
        <button type="button" class="btn btn-ghost btn-sm gap-1 px-2 text-xs" disabled={saving || selected.length === draft.cards.length}
          onclick={() => { for (const c of draft.cards) c.keep = true; }}><Check size={15}/>Approve all</button>
        <button type="button" class="btn btn-ghost btn-sm gap-1 px-2 text-xs" disabled={saving || rejected === draft.cards.length}
          onclick={() => { for (const c of draft.cards) c.keep = false; }}><X size={15}/>Reject all</button>
      </div>
    {/if}
  </div>
  <div bind:this={list} class="max-h-[clamp(16rem,52dvh,38rem)] divide-y divide-base-300 overflow-y-auto rounded-xl border border-base-300">
    {#each draft.cards as card, i}
      <div class={['px-2 sm:px-3', { 'bg-primary/5':card.keep, 'bg-base-200/60':card.keep === false }]}>
        <div class="flex items-center gap-1 py-1">
          <button type="button" class="flex min-w-0 flex-1 items-center gap-2 rounded-lg py-1 text-start hover:bg-base-200"
            aria-expanded={expanded === i} title="View and edit card {i+1}" onclick={() => expanded = expanded === i ? -1 : i}>
            <span class="hidden w-5 shrink-0 text-center text-xs text-base-content/60 tabular-nums sm:block">{i+1}</span>
            <span class="min-w-0 flex-1 text-sm leading-5">
              <span class="block truncate font-medium" dir="auto">
                {#if job.cards[i].noteId}<span class="mr-1 rounded bg-primary/10 px-1 text-xs text-primary">Edit</span>{/if}
                {card.front || 'Missing front'}
              </span>
              <span class="block truncate text-base-content/70" dir="auto">{card.back || 'Missing back'}</span>
            </span>
            <ChevronDown size={14} class={expanded === i ? 'rotate-180' : 'opacity-50'}/>
          </button>
          <button type="button" class="btn btn-ghost btn-square btn-sm aria-pressed:bg-success aria-pressed:text-success-content"
            title="Approve" aria-label="Approve card {i+1}" aria-pressed={card.keep === true} disabled={saving}
            onclick={() => card.keep = card.keep ? null : true}><Check size={17}/></button>
          <button type="button" class="btn btn-ghost btn-square btn-sm aria-pressed:bg-error aria-pressed:text-error-content"
            title="Reject" aria-label="Reject card {i+1}" aria-pressed={card.keep === false} disabled={saving}
            onclick={() => card.keep = card.keep === false ? null : false}><X size={17}/></button>
        </div>
        {#if expanded === i}
          <div class="space-y-2 pb-3 text-xs">
            {#if job.cards[i].noteId}
              <div class="rounded-lg bg-base-200 p-2 text-sm [overflow-wrap:anywhere]">
                <p class="mb-1 text-xs font-semibold">Current card</p>
                <p dir="auto">{job.cards[i].originalFront}</p><p dir="auto">{job.cards[i].originalBack}</p>
              </div>
            {/if}
            <div class="grid gap-2 sm:grid-cols-2">
              <label class="grid gap-1 font-medium">Front
                <textarea dir="auto" class="textarea min-h-20 w-full [field-sizing:content]" maxlength="600" bind:value={card.front} disabled={saving}></textarea>
              </label>
              <label class="grid gap-1 font-medium">Back
                <textarea dir="auto" class="textarea min-h-20 w-full [field-sizing:content]" maxlength="2000" bind:value={card.back} disabled={saving}></textarea>
              </label>
            </div>
            {#if job.cards[i].source}<p class="text-base-content/70 [overflow-wrap:anywhere]">Source {job.cards[i].source} · {job.sources[job.cards[i].source-1]?.name}</p>{/if}
          </div>
        {/if}
      </div>
    {/each}
    {#if isActive(job)}
      <p class="flex items-center gap-2 p-3 text-sm text-base-content/70" role="status">
        <span class="loading loading-dots loading-sm"></span>{draft.cards.length ? 'Writing more cards…' : 'Writing the first card…'}
      </p>
    {/if}
  </div>
  <div class="flex flex-wrap justify-between gap-1 text-xs text-base-content/70">
    <span role="status">{selected.length} approved · {rejected} rejected · {draft.cards.length - selected.length - rejected} pending</span>
    <span>{storageWarning ? 'Edits may be lost on refresh.' : 'Edits stay in this tab.'}</span>
  </div>
  {#if ready}
    {#if !job.destination}
      <label class="flex items-center gap-3 text-sm font-medium">Deck name
        <input class="input input-sm min-w-0 flex-1" maxlength="140" required bind:value={draft.title} disabled={saving} />
      </label>
    {/if}
    {#if invalid || duplicate || error}
      <p class="text-sm text-error" role="alert">{invalid ? 'Fill both sides of each approved card.' : duplicate ? 'Two approved cards have the same front.' : error}</p>
    {/if}
    <button class="btn btn-primary w-full" disabled={saving || refining || !draft.title.trim() || !selected.length || invalid || duplicate}>
      {saving ? 'Saving…' : (job.destination ? 'Apply changes' : 'Create deck') + ' · ' + selected.length + (selected.length === 1 ? ' card' : ' cards')}
    </button>
    <p class="text-center text-xs text-base-content/70">Only approved cards will be saved. Open a row to edit it.</p>
  {:else}
    <p class="text-xs text-base-content/70">Open a row to edit. New cards start pending. Save approved cards when generation finishes.</p>
  {/if}
</form>

{#if ready}
<form onsubmit={refine} class="min-w-0 space-y-2">
  <div class="flex flex-wrap items-end gap-2 rounded-xl border border-base-300 p-2 focus-within:border-primary">
    <textarea class="min-h-12 min-w-0 flex-[1_1_14rem] resize-y p-2 text-sm outline-none" aria-label="Refine proposal" maxlength="4000" bind:value={request}
      disabled={refining || saving} placeholder="Ask for changes, e.g. add pronunciation and simpler examples"
      onkeydown={e => { if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) e.currentTarget.form?.requestSubmit(); }}></textarea>
    <button class="btn btn-soft btn-primary btn-sm ml-auto" disabled={!canRefine}>
      {refining ? 'Sending…' : 'Refine draft'}
    </button>
  </div>
  <p class="text-xs text-base-content/65">{selected.length ? 'Revises approved cards only.' : 'Revises all cards except rejected ones.'} You can return to this version.</p>
  {#if refineError}<p class="text-sm text-error" role="alert">{refineError}</p>{/if}
</form>
{/if}
