<script lang="ts">
  import { untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { ConnectError } from '@connectrpc/connect';
  import { agentClient } from '#lib/api/client.ts';
  import { refreshJobs } from '#lib/agent.svelte.ts';
  import type { Job } from '$api/agent/v1/agent_pb.js';

  let { job }: { job: Job } = $props();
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
  let error = $state('');
  let storageWarning = $state(false);
  const selected = $derived(draft.cards.filter(c => c.keep));
  const invalid = $derived(selected.some(c => !c.front.trim() || !c.back.trim()));
  const duplicate = $derived(new Set(selected.map(c => c.front.trim().toLowerCase().replace(/\s+/g,' '))).size < selected.length);
  $effect(() => {
    if (saving) return;
    try { sessionStorage.setItem(key,JSON.stringify(draft)); } catch { storageWarning = true; }
  });

  async function publish(event: SubmitEvent) {
    event.preventDefault();
    if (saving || invalid || duplicate || !selected.length || !draft.title.trim()) return;
    saving = true;
    error = '';
    try {
      const result = await agentClient.publishJob({ id:job.id, title:draft.title, cards:selected.map(({front,back,source}) => ({front,back,source})) });
      try { sessionStorage.removeItem(key); } catch { /* Storage may be disabled. */ }
      void refreshJobs();
      await goto('/decks/' + result.deckId);
    } catch (e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not confirm the save. Retry to open your deck.';
      saving = false;
    }
  }
</script>

<form class="space-y-4" onsubmit={publish}>
  <p class="text-sm text-base-content/70">Check the answers and deselect any you want to skip. {storageWarning ? 'Edits may be lost on refresh.' : 'Edits stay in this tab.'}</p>
  <label class="grid gap-1.5 text-sm font-medium">Deck name
    <input class="input w-full" maxlength="140" required bind:value={draft.title} disabled={saving} />
  </label>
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
        {#if card.source}<span class="ml-auto text-xs font-normal text-base-content/70">Source {card.source}</span>{/if}
      </label>
      <div class="grid gap-3 sm:grid-cols-2">
        <label class="grid gap-1 text-xs font-medium text-base-content/70">Front
          <textarea class="textarea min-h-24 w-full text-sm text-base-content" maxlength="600" bind:value={card.front} disabled={!card.keep || saving}></textarea>
        </label>
        <label class="grid gap-1 text-xs font-medium text-base-content/70">Back
          <textarea class="textarea min-h-24 w-full text-sm text-base-content" maxlength="2000" bind:value={card.back} disabled={!card.keep || saving}></textarea>
        </label>
      </div>
    </div>
  {/each}
  <div class="sticky bottom-16 z-10 bg-base-100 py-3 md:bottom-0">
    {#if invalid || duplicate || error}
      <p class="mb-2 text-sm text-error" role="alert">{invalid ? 'Fill both sides of each selected card.' : duplicate ? 'Two selected cards have the same front.' : error}</p>
    {/if}
    <button class="btn btn-primary w-full" disabled={saving || !draft.title.trim() || !selected.length || invalid || duplicate}>
      {saving ? 'Creating…' : 'Create deck · ' + selected.length + (selected.length === 1 ? ' card' : ' cards')}
    </button>
  </div>
</form>
