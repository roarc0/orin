<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { agentClient } from '#lib/api/client.ts';
  import type { Job } from '$api/agent/v1/agent_pb.js';
  import { isActive, refreshJobs } from '#lib/agent.svelte.ts';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import Trash from '@lucide/svelte/icons/trash';
  import Draft from './Draft.svelte';

  let { id, ready }: { id: string; ready: boolean } = $props();
  let job = $state.raw<Job | null>(null);
  let busy = $state(false);
  let error = $state('');
  let confirmDelete = $state(false);
  let timer: ReturnType<typeof setTimeout>;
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
      if (isActive(result)) timer = setTimeout(update, 2500);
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

<section class="surface space-y-5 rounded-2xl p-5 shadow-none sm:p-7">
  {#if error}
    <div role="alert" class="alert alert-error">{error}<button class="btn btn-sm" onclick={() => update()}>Refresh</button></div>
  {:else if !job}
    <span class="loading loading-spinner" aria-label="Loading draft"></span>
  {/if}
  {#if job}
    <div>
      <p class="mb-2 text-xs font-semibold tracking-widest text-base-content/65 uppercase">{job.status === 'ready' ? 'Review draft' : job.status}</p>
      <h2 class="text-2xl font-semibold tracking-tight [overflow-wrap:anywhere]">{job.title}</h2>
      <p class="mt-1 text-sm text-base-content/70">{job.model}
        {#if job.status !== 'published'} · {job.cards.length} of {job.target} cards drafted{/if}
      </p>
    </div>
    {#if isActive(job)}
      <div class="rounded-xl bg-base-200 p-4" role="status">
        <div class="flex items-center justify-between gap-3 text-sm font-medium">
          <span class="min-w-0 [overflow-wrap:anywhere]">{job.step}</span>
          <span class="shrink-0 tabular-nums">{job.completed} / {job.total}</span>
        </div>
        <progress class="progress progress-primary mt-3 h-2" value={job.completed} max={job.total} aria-label="Completed steps"></progress>
        <p class="mt-3 text-sm text-base-content/70">You can close this tab. Orin saves progress after each step.</p>
      </div>
      <button class="btn btn-soft" disabled={busy} onclick={() => update('cancel')}>Cancel generation</button>
    {:else if job.status === 'published'}
      {#if job.deckId}
        <a class="btn btn-primary" href="/decks/{job.deckId}">Open deck <ArrowRight size={16} /></a>
      {:else}<p>This deck was deleted.</p>{/if}
    {:else if job.status !== 'ready'}
      <p class="text-sm" role="status">{job.error || 'Generation cancelled.'} {job.completed} of {job.total} steps saved.</p>
      <button class="btn btn-primary" disabled={busy || !ready} onclick={() => update('retry')}>Resume from saved step</button>
    {/if}
    {#if job.sources.length}
      <details class="rounded-xl border border-base-300 p-4 text-sm">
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
    {#if job.status === 'ready'}
      <Draft {job} />
    {/if}
    {#if !isActive(job)}
      <div class="border-t border-base-300 pt-3">
        {#if confirmDelete}
          <p class="mb-2 text-sm">Delete this job and its saved material? Published decks will stay in your library.</p>
          <button class="btn btn-error btn-sm" disabled={busy} onclick={() => update('delete')}>Delete job</button>
          <button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => confirmDelete = false}>Keep</button>
        {:else}
          <button class="btn btn-ghost btn-sm" onclick={() => confirmDelete = true}><Trash size={15} /> Delete job</button>
        {/if}
      </div>
    {/if}
  {/if}
</section>
