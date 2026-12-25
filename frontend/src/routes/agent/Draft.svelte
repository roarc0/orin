<script lang="ts">
  import { tick, untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { agentClient } from '#lib/api/client.ts';
  import { isActive, refreshJobs } from '#lib/agent.svelte.ts';
  import Check from '@lucide/svelte/icons/check';
  import X from '@lucide/svelte/icons/x';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import type { Job, Model, DraftCard } from '$api/agent/v1/agent_pb.js';

  let { job, model, reviewed, reload }: {
    job: Job; model: Model | null; reviewed: (job: Job) => void; reload: () => void;
  } = $props();
  const key = untrack(() => 'draft-' + job.id);
  const ready = $derived(!isActive(job));
  const editable = (c: DraftCard) => ({ front:c.front, back:c.back });
  const fresh = () => ({ version:job.reviewVersion, title:job.title, cards:job.cards.map(editable) });

  function initial() {
    const draft = fresh();
    try {
      const saved = JSON.parse(sessionStorage.getItem(key) ?? 'null') as typeof draft | null;
      if (saved && (saved.version ?? 0) === job.reviewVersion && saved.cards.length <= draft.cards.length) {
        draft.title = saved.title;
        draft.cards.splice(0, saved.cards.length, ...saved.cards);
      }
    } catch { /* Storage may be disabled. */ }
    return draft;
  }
  let draft = $state(untrack(initial));
  let description = $state(untrack(() => job.suggestedDescription || job.description));
  let expanded = $state(-1);
  let list = $state<HTMLDivElement>();
  let saving = $state(false);
  let refining = $state(false);
  let request = $state('');
  let refineError = $state('');
  let error = $state('');
  let storageWarning = $state(false);
  const approved = $derived(job.cards.filter(c => c.decision === 'approved').length);
  const rejected = $derived(job.cards.filter(c => c.decision === 'rejected').length);
  const busy = $derived(saving || refining);
  const canRefine = $derived(ready && !!request.trim() && !busy && model?.status === 'ready'
    && draft.cards.every((c,i) => job.cards[i]?.decision === 'rejected' || (c.front.trim() && c.back.trim())));
  const edited = (i:number) => draft.cards[i].front !== job.cards[i].front || draft.cards[i].back !== job.cards[i].back;

  $effect.pre(() => {
    const cards = job.cards;
    if (draft.version !== job.reviewVersion) {
      draft = fresh();
      description = job.suggestedDescription || job.description;
      return;
    }
    const count = untrack(() => draft.cards.length);
    if (cards.length <= count) return;
    const follow = list && expanded < 0 && list.scrollHeight - list.scrollTop - list.clientHeight < 16;
    draft.cards.push(...cards.slice(count).map(editable));
    if (follow) void tick().then(() => list?.scrollTo(0, list.scrollHeight));
  });
  $effect(() => {
    try { sessionStorage.setItem(key,JSON.stringify(draft)); } catch { storageWarning = true; }
  });

  async function decide(action:'approve'|'reject'|'description', index?:number) {
    if (busy) return;
    const approve = action === 'approve';
    const changes = action === 'description' ? [] : draft.cards.flatMap((c,i) => {
      if (index !== undefined && i !== index) return [];
      if (approve ? job.cards[i].decision === 'approved' && !edited(i) : job.cards[i].decision === 'rejected') return [];
      return [{number:i+1,approve,front:c.front.trim(),back:c.back.trim()}];
    });
    if (!changes.length && action !== 'description') return;
    error = '';
    if (approve && !job.destination && !draft.title.trim()) {error = 'Choose a name for your deck.'; return;}
    const missing = changes.find(c => approve && (!c.front || !c.back));
    if (missing) {expanded = missing.number - 1; error = 'Fill both sides of card ' + missing.number + '.'; return;}
    saving = true;
    try {
      const result = await agentClient.reviewJob({
        id:job.id, reviewVersion:job.reviewVersion, changes, title:draft.title.trim(),
        description: action === 'description' || (!job.destination && approve) ? description.trim() : undefined,
      });
      // Keep other unsaved text edits as more cards arrive.
      draft.version = result.reviewVersion;
      for (const change of changes) draft.cards[change.number-1] = editable(result.cards[change.number-1]);
      if (action === 'description' || !job.destination && approve) description = result.description;
      reviewed(result);
    } catch (e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not confirm the change. Refresh to check the deck.';
      if (e instanceof ConnectError && e.code === Code.Aborted) reload();
    } finally { saving = false; }
  }

  async function refine(event: SubmitEvent) {
    event.preventDefault();
    if (!canRefine || !model) return;
    refining = true;
    refineError = '';
    try {
      const result = await agentClient.createJob({
        prompt: request.trim(), parentId: job.id, model: model.name, endpoint: model.endpoint,
        reviewVersion: job.reviewVersion, previous: draft.cards.map(({front,back}) => ({front,back})),
      });
      void refreshJobs();
      await goto('/agent?job=' + result.id);
    } catch (e) {
      if (e instanceof ConnectError && e.code === Code.Aborted) reload();
      refineError = e instanceof ConnectError ? e.rawMessage : 'Could not start a revision. Check history before retrying.';
    } finally { refining = false; }
  }
</script>

{#if job.cards.length || isActive(job)}
<section class="proposal min-w-0 space-y-3">
  {#if !job.destination}
    <label class="flex items-center gap-3 text-sm font-medium">Deck name
      <input class="input input-sm min-w-0 flex-1" maxlength="140" required bind:value={draft.title} disabled={busy} />
    </label>
  {/if}
  <p class="text-xs text-base-content/70">{job.destination ? 'Approvals save immediately. Reject to undo.' : 'First approval creates the deck. Approvals save immediately.'}</p>
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h3 class="font-semibold">Proposed cards <span class="ml-1 text-sm font-normal text-base-content/65 tabular-nums">{draft.cards.length}{isActive(job) ? ' / ' + job.target : ''}</span></h3>
    {#if draft.cards.length}
      <div class="flex gap-1">
        <button type="button" class="btn btn-ghost btn-sm gap-1 px-2 text-xs" disabled={busy || (approved === draft.cards.length && !draft.cards.some((_,i) => edited(i)))}
          onclick={() => decide('approve')}><Check size={15}/>Approve all</button>
        <button type="button" class="btn btn-ghost btn-sm gap-1 px-2 text-xs" disabled={busy || rejected === draft.cards.length}
          onclick={() => decide('reject')}><X size={15}/>Reject all</button>
      </div>
    {/if}
  </div>
  <div bind:this={list} class="max-h-[clamp(16rem,52dvh,38rem)] divide-y divide-base-300 overflow-y-auto rounded-xl border border-base-300">
    {#each draft.cards as card, i}
      <div class={['px-2 sm:px-3', { 'bg-primary/5':job.cards[i].decision === 'approved', 'bg-base-200/60':job.cards[i].decision === 'rejected' }]}>
        <div class="flex items-center gap-1 py-1">
          <button type="button" class="flex min-w-0 flex-1 items-center gap-2 rounded-lg py-1 text-start hover:bg-base-200"
            aria-expanded={expanded === i} title="View and edit card {i+1}" onclick={() => expanded = expanded === i ? -1 : i}>
            <span class="w-4 shrink-0 text-center text-xs text-base-content/60 tabular-nums">{i+1}</span>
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
            title={job.cards[i].decision === 'approved' ? 'Saved in deck' : 'Approve and save'} aria-label="Approve card {i+1}" aria-pressed={job.cards[i].decision === 'approved'} disabled={busy}
            onclick={() => decide('approve',i)}><Check size={17}/></button>
          <button type="button" class="btn btn-ghost btn-square btn-sm aria-pressed:bg-error aria-pressed:text-error-content"
            title={job.cards[i].decision === 'approved' ? 'Undo this change and reject' : 'Reject'} aria-label="Reject card {i+1}" aria-pressed={job.cards[i].decision === 'rejected'} disabled={busy}
            onclick={() => decide('reject',i)}><X size={17}/></button>
        </div>
        {#if expanded === i}
          <div class="space-y-2 pb-3 text-xs">
            {#if job.cards[i].noteId}
              <div class="rounded-lg bg-base-200 p-2 text-sm [overflow-wrap:anywhere]">
                <p class="mb-1 text-xs font-semibold">Original card</p>
                <p dir="auto">{job.cards[i].originalFront}</p><p dir="auto">{job.cards[i].originalBack}</p>
              </div>
            {/if}
            <div class="grid gap-2 sm:grid-cols-2">
              <label class="grid gap-1 font-medium">Front
                <textarea dir="auto" class="textarea min-h-20 w-full [field-sizing:content]" maxlength="600" bind:value={card.front} disabled={busy}></textarea>
              </label>
              <label class="grid gap-1 font-medium">Back
                <textarea dir="auto" class="textarea min-h-20 w-full [field-sizing:content]" maxlength="2000" bind:value={card.back} disabled={busy}></textarea>
              </label>
            </div>
            {#if edited(i)}
              <div class="flex items-center gap-2">
                <button class="btn btn-primary btn-sm" disabled={busy} onclick={() => decide('approve',i)}>{job.cards[i].decision === 'approved' ? 'Save changes' : 'Approve and save'}</button>
                <button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => draft.cards[i] = editable(job.cards[i])}>Reset</button>
              </div>
            {/if}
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
    <span role="status">{saving ? 'Saving…' : approved + ' saved · ' + rejected + ' rejected · ' + (job.cards.length - approved - rejected) + ' pending'}</span>
    {#if storageWarning}<span>Unsaved edits may be lost on refresh.</span>{/if}
  </div>
  <details class="text-sm">
    <summary class="cursor-pointer font-medium">
      {job.destination && job.suggestedDescription && job.suggestedDescription !== job.description ? 'Suggested description' : 'Deck description'}
      {#if !job.destination}<span class="text-xs font-normal text-base-content/65"> · Included on creation</span>{/if}
    </summary>
    {#if job.destination && job.description}
      <p class="mt-2 text-xs text-base-content/70 [overflow-wrap:anywhere]">Current · {job.description}</p>
    {/if}
    <textarea class="textarea mt-2 w-full" aria-label="Deck description" dir="auto" maxlength="500" bind:value={description} disabled={busy}></textarea>
    {#if job.destination}
      <button class="btn btn-sm btn-soft mt-1" disabled={busy || description.trim() === job.description} onclick={() => decide('description')}>Update description</button>
    {/if}
  </details>
  {#if error}<p class="text-sm text-error" role="alert">{error}</p>{/if}
</section>
{/if}

<form onsubmit={refine} class="min-w-0 space-y-2">
  <div class="flex flex-wrap items-end gap-2 rounded-xl border border-base-300 p-2 focus-within:border-primary">
    <textarea class="min-h-12 min-w-0 flex-[1_1_14rem] resize-y p-2 text-sm outline-none" aria-label="Refine proposal" maxlength="4000" bind:value={request}
      disabled={refining || saving} placeholder="Ask for more cards or changes, e.g. add pronunciation to card 2"
      onkeydown={e => { if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) e.currentTarget.form?.requestSubmit(); }}></textarea>
    <button class="btn btn-soft btn-primary btn-sm ml-auto" disabled={!canRefine}>
      {refining ? 'Sending…' : 'Send follow-up'}
    </button>
  </div>
  <p class="text-xs text-base-content/65">{ready ? 'Ask for additions or refer to a card by number. You approve each change.' : 'You can send a follow-up when generation finishes.'}</p>
  {#if refineError}<p class="text-sm text-error" role="alert">{refineError}</p>{/if}
</form>
