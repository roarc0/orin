<script lang="ts">
  import { untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { ConnectError } from '@connectrpc/connect';
  import { agentClient } from '#lib/api/client.ts';
  import { refreshJobs } from '#lib/agent.svelte.ts';
  import type { Job, Model } from '$api/agent/v1/agent_pb.js';

  let { job, model }: { job: Job; model: Model | null } = $props();
  const key = untrack(() => 'draft-' + job.id);
  function initial() {
    const draft = { title: job.title, cards: job.cards.map(c => ({ front:c.front, back:c.back, source:c.source, keep:true })) };
    try {
      const saved = JSON.parse(sessionStorage.getItem(key) ?? 'null');
      if (saved?.cards?.length === draft.cards.length) return saved as typeof draft;
    } catch { /* Storage may be disabled. */ }
    return draft;
  }
  let draft = $state(untrack(initial));
  let saving = $state(false);
  let refining = $state(false);
  let request = $state('');
  let refineError = $state('');
  let error = $state('');
  let storageWarning = $state(false);
  const selected = $derived(draft.cards.filter(c => c.keep));
  const invalid = $derived(selected.some(c => !c.front.trim() || !c.back.trim()));
  const duplicate = $derived(new Set(selected.map(c => c.front.trim().toLowerCase().replace(/\s+/g,' '))).size < selected.length);
  $effect(() => {
    if (saving) return;
    try { sessionStorage.setItem(key,JSON.stringify(draft)); } catch { storageWarning = true; }
  });

  async function refine(event: SubmitEvent) {
    event.preventDefault();
    if (!request.trim() || saving || refining || !selected.length || invalid || !model || model.status !== 'ready') return;
    refining = true;
    refineError = '';
    try {
      const result = await agentClient.createJob({
        prompt: request.trim(), parentId: job.id, model: model.name, endpoint: model.endpoint,
        previous: selected.map(({front,back}) => ({front,back})),
      });
      void refreshJobs();
      await goto('/agent?job=' + result.id);
    } catch (e) {
      refineError = e instanceof ConnectError ? e.rawMessage : 'Could not start a revision. Check history before retrying.';
    } finally { refining = false; }
  }

  async function publish(event: SubmitEvent) {
    event.preventDefault();
    if (saving || refining || invalid || duplicate || !selected.length || !draft.title.trim()) return;
    saving = true;
    error = '';
    try {
      const result = await agentClient.publishJob({ id:job.id, title:draft.title, cards:draft.cards.flatMap((c,i) => c.keep ? [{front:c.front,back:c.back,source:c.source,noteId:job.cards[i].noteId}] : []) });
      try { sessionStorage.removeItem(key); } catch { /* Storage may be disabled. */ }
      void refreshJobs();
      await goto('/decks/' + result.deckId);
    } catch (e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not confirm the save. Retry to open your deck.';
      saving = false;
    }
  }
</script>

<form onsubmit={refine} class="min-w-0 space-y-2">
  <div class="flex flex-wrap items-end gap-2 rounded-xl border border-base-300 p-2 focus-within:border-primary">
    <textarea class="min-h-12 min-w-0 flex-[1_1_14rem] resize-y p-2 text-sm outline-none" aria-label="Refine proposal" maxlength="4000" bind:value={request}
      disabled={refining || saving} placeholder="Ask for changes, e.g. add pronunciation and simpler examples"
      onkeydown={e => { if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) e.currentTarget.form?.requestSubmit(); }}></textarea>
    <button class="btn btn-soft btn-primary btn-sm ml-auto" disabled={!request.trim() || model?.status !== 'ready' || refining || saving || !selected.length || invalid}>
      {refining ? 'Sending…' : 'Refine draft'}
    </button>
  </div>
  <p class="text-xs text-base-content/65">Revises the selected cards. You can return to this version.</p>
  {#if refineError}<p class="text-sm text-error" role="alert">{refineError}</p>{/if}
</form>

<form class="proposal min-w-0 space-y-4" onsubmit={publish}>
  <h3 class="text-lg font-semibold">Proposed cards · {job.cards.length}</h3>
  <p class="text-sm text-base-content/70">Check the answers and deselect any you want to skip. {storageWarning ? 'Edits may be lost on refresh.' : 'Edits stay in this tab.'}</p>
  {#if !job.destination}
  <label class="grid gap-1.5 text-sm font-medium">Deck name
    <input class="input w-full" maxlength="140" required bind:value={draft.title} disabled={saving} />
  </label>
  {/if}
  <div class="flex items-center justify-between gap-2 border-b border-base-300 pb-3 text-sm">
    <label class="flex items-center gap-2">
      <input type="checkbox" class="checkbox checkbox-primary checkbox-sm" checked={selected.length === draft.cards.length} disabled={saving}
        onchange={e => { for (const c of draft.cards) c.keep = e.currentTarget.checked; }} />
      Select all
    </label>
    <span>{selected.length} selected</span>
  </div>
  {#each draft.cards as card, i}
    <div class="space-y-3 rounded-xl border border-base-300 p-3 sm:p-4">
      <label class="flex items-center gap-2 text-sm font-semibold">
        <input type="checkbox" class="checkbox checkbox-primary checkbox-sm" bind:checked={card.keep} disabled={saving} />
        Card {i+1}
        {#if job.destination}<span class="rounded-md bg-primary/10 px-1.5 py-0.5 text-xs font-medium text-primary">{job.cards[i].noteId ? 'Edit' : 'New'}</span>{/if}
        {#if card.source}<span class="ml-auto text-xs font-normal text-base-content/70">Source {card.source}</span>{/if}
      </label>
      {#if job.cards[i].noteId}
        <div class="rounded-lg bg-base-200 p-3 text-sm [overflow-wrap:anywhere]">
          <p class="mb-1 text-xs font-semibold">Current card</p>
          <p dir="auto">{job.cards[i].originalFront}</p><p dir="auto">{job.cards[i].originalBack}</p>
        </div>
      {/if}
      <div class="grid gap-3 sm:grid-cols-2">
        <label class="grid gap-1 text-xs font-medium text-base-content/70">Front
          <textarea dir="auto" class="textarea [field-sizing:content] min-h-24 w-full text-sm text-base-content" maxlength="600" bind:value={card.front} disabled={!card.keep || saving}></textarea>
        </label>
        <label class="grid gap-1 text-xs font-medium text-base-content/70">Back
          <textarea dir="auto" class="textarea [field-sizing:content] min-h-24 w-full text-sm text-base-content" maxlength="2000" bind:value={card.back} disabled={!card.keep || saving}></textarea>
        </label>
      </div>
    </div>
  {/each}
  <div class="sticky bottom-16 z-10 bg-base-100 py-3 md:bottom-0">
    {#if invalid || duplicate || error}
      <p class="mb-2 text-sm text-error" role="alert">{invalid ? 'Fill both sides of each selected card.' : duplicate ? 'Two selected cards have the same front.' : error}</p>
    {/if}
    <button class="btn btn-primary w-full" disabled={saving || refining || !draft.title.trim() || !selected.length || invalid || duplicate}>
      {saving ? 'Saving…' : (job.destination ? 'Apply changes · ' : 'Create deck · ') + selected.length + (selected.length === 1 ? ' card' : ' cards')}
    </button>
  </div>
</form>
