<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { agentClient } from '#lib/api/client.ts';
  import type { Model } from '$api/agent/v1/agent_pb.js';
  import { activity, inbox, isActive, pendingCount, refreshJobs } from '#lib/agent.svelte.ts';
  import Inbox from '@lucide/svelte/icons/inbox';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import Plus from '@lucide/svelte/icons/plus';
  import Cpu from '@lucide/svelte/icons/cpu';
  import RefreshCw from '@lucide/svelte/icons/refresh-cw';
  import History from '@lucide/svelte/icons/rotate-ccw-clock';
  import Composer from './Composer.svelte';
  import JobDetail from './JobDetail.svelte';

  const id = $derived(page.url.searchParams.get('job'));
  const scope = $derived(page.url.searchParams.get('inbox'));
  const queue = $derived(inbox(scope || 'all'));
  const next = $derived(queue.find(j => j.id !== id));
  const count = $derived(pendingCount(inbox()));
  let query = $state('');
  let filter = $state('All');
  let expanded = $state(false);
  let results = $state.raw<Set<string>>();
  let searchFailed = $state(false);
  $effect(() => {
    const term = query.trim();
    const jobs = activity.jobs;
    results = undefined;
    searchFailed = false;
    if (!term || !jobs.length) return;
    const controller = new AbortController();
    const timeout = setTimeout(async () => {
      try {
        const response = await agentClient.listJobs({query:term}, {signal:controller.signal, timeoutMs:10000});
        if (!controller.signal.aborted) results = new Set(response.jobs.map(j => j.id));
      } catch { if (!controller.signal.aborted) searchFailed = true; }
    }, 200);
    return () => {clearTimeout(timeout); controller.abort();};
  });
  const matches = $derived(activity.jobs.filter(job =>
    (filter === 'All' || (filter === 'Running' ? isActive(job) : job.pending > 0)) &&
    (!query.trim() || results?.has(job.id) || (job.title+' '+job.destinationName).toLowerCase().includes(query.trim().toLowerCase()))
  ));
  let model = $state.raw<Model | null>(null);
  let checking = $state(false);
  let disconnected = $state(false);
  let timer: ReturnType<typeof setTimeout>;
  let mounted = false;
  const labels: Record<string,string> = {
    ready: 'Online', starting: 'Starting…', offline: 'Offline', busy: 'Port in use',
    mismatch: 'Different model loaded', failed: 'Start failed', unauthorized: 'Check credentials'
  };

  async function check(start = false) {
    if (checking) return;
    clearTimeout(timer);
    checking = true;
    try {
      model = start ? await agentClient.startModel({}) : await agentClient.getModel({});
      disconnected = false;
    } catch {
      model = null;
      disconnected = true;
    } finally {
      checking = false;
      if (mounted) timer = setTimeout(check, model?.status === 'starting' ? 2500 : 20000);
    }
  }

  onMount(() => {
    mounted = true;
    void check();
    void refreshJobs();
    return () => { mounted = false; clearTimeout(timer); };
  });
</script>

<svelte:head><title>{scope ? 'Agent inbox' : 'Deck builder'} | Orin</title></svelte:head>

<header class="mb-4 flex flex-wrap items-center justify-between gap-3 lg:mb-6">
  <div class={scope && id ? 'max-sm:sr-only' : ''}>
    <h1 class="text-xl font-semibold tracking-tight sm:text-3xl">{scope ? 'Agent inbox' : 'Deck builder'}</h1>
    {#if !scope}
      <p class={["mt-1 text-base-content/70", { "max-lg:hidden":id }]}>Create a deck or improve one you already study.</p>
    {:else if !id && queue.length}
      <p class="mt-1 text-sm text-base-content/70">{pendingCount(queue)} pending across {queue.length} {queue.length === 1 ? 'draft' : 'drafts'}</p>
    {/if}
  </div>
  <div class="flex flex-wrap gap-2">
    {#if (scope !== 'all' || id) && (count || scope)}
      <a class="btn btn-soft btn-sm sm:btn-md" href="/agent?inbox=all"><Inbox size={16} /> {scope ? 'All pending' : 'Inbox'} ({count})</a>
    {/if}
    {#if scope && id && next}
      <a class="btn btn-primary btn-sm sm:btn-md" href="/agent?inbox={encodeURIComponent(scope)}&job={next.id}">Next draft <ArrowRight size={16}/></a>
    {:else if id || scope}
      <a class="btn btn-primary btn-sm sm:btn-md" href="/agent"><Plus size={16} /> New request</a>
    {/if}
  </div>
</header>

{#if scope && !id}
  <section class="surface divide-y divide-base-300 rounded-2xl shadow-none" aria-label="Drafts awaiting review">
    {#if activity.failed}
      <p class="p-5" role="alert">Inbox unavailable. <button class="link" onclick={refreshJobs}>Retry</button></p>
    {:else if activity.loading}
      <span class="loading loading-spinner m-5" aria-label="Loading inbox"></span>
    {:else}
      {#each queue as job (job.id)}
        <a href="/agent?inbox={encodeURIComponent(scope)}&job={job.id}" class="flex items-center gap-3 p-4 hover:bg-primary/5 sm:p-5">
          <div class="min-w-0 flex-1">
            <p class="truncate text-xs font-medium text-base-content/70">{job.destinationName || 'New deck'} · {new Date(job.createdAt).toLocaleDateString()}{isActive(job) ? ' · Generating' : ''}</p>
            <p class="mt-1 line-clamp-2 font-semibold [overflow-wrap:anywhere]">{job.title}</p>
          </div>
          <span class="text-sm font-medium text-primary">{job.pending} pending</span><ArrowRight size={16} class="text-primary"/>
        </a>
      {:else}
        <p class="p-5" role="status">No pending cards. You can revisit saved decisions in <a class="link" href="/agent">Conversations</a>.</p>
      {/each}
    {/if}
  </section>
{:else}
<div class="grid items-start gap-4 lg:grid-cols-[16rem_minmax(0,1fr)] xl:gap-6">
  <aside class="surface min-w-0 rounded-2xl p-4 shadow-none lg:sticky lg:top-20">
    <h2 class="hidden items-center gap-2 font-semibold lg:flex"><History size={17}/> Conversations</h2>
    <button class="flex w-full items-center gap-2 text-sm font-semibold lg:hidden" aria-expanded={expanded}
      onclick={() => expanded = !expanded}><History size={16}/> Conversations ({activity.jobs.length})
      <span class="ml-auto text-primary">{expanded ? 'Hide' : 'Browse'}</span>
    </button>
    <div class={['mt-3 space-y-3', { 'max-lg:hidden': !expanded }]}>
      <input type="search" class="input input-sm w-full" aria-label="Search conversations" maxlength="500" placeholder="Search messages or decks" bind:value={query}/>
      <div class="flex gap-1">
        {#each ['All','Running','Pending'] as tab}
          <button class={['btn btn-xs rounded-full',filter === tab ? 'btn-primary btn-soft' : 'btn-ghost']}
            aria-pressed={filter === tab} onclick={() => filter = tab}>{tab}</button>
        {/each}
      </div>
    {#if activity.failed}
      <p class="text-sm" role="alert">History unavailable. <button class="link" onclick={refreshJobs}>Retry</button></p>
    {:else if activity.loading}
      <span class="loading loading-spinner loading-sm"></span>
    {:else if !activity.jobs.length}
      <p class="text-sm leading-relaxed text-base-content/65">Your drafts will appear here. You can leave while they run and come back later.</p>
    {/if}
    {#if searchFailed}<p class="text-xs text-error" role="alert">Message search unavailable. Showing title and deck matches.</p>{/if}
    <div class="max-h-[42dvh] space-y-1 overflow-y-auto">
      {#each matches as job (job.id)}
        <a onclick={() => expanded = false} href="/agent?job={job.id}" class="block rounded-xl p-3 hover:bg-base-200 aria-[current=page]:bg-primary/10"
          aria-current={job.id === id ? 'page' : undefined}>
          <p class="truncate text-sm font-semibold">{job.title}</p>
          {#if job.destinationName}<p class="truncate text-xs text-base-content/65">{job.destinationName}</p>{/if}
          <div class="mt-1 flex justify-between gap-2 text-xs text-base-content/75">
            <span>{job.pending ? job.pending + ' pending' : isActive(job) ? job.completed + ' of ' + job.total + ' steps' : job.reviewed ? 'Reviewed' : job.status}</span>
            <time datetime={job.createdAt}>{new Date(job.createdAt).toLocaleDateString(undefined,{month:'short',day:'numeric'})}</time>
          </div>
          {#if isActive(job)}
            <progress class="progress progress-primary mt-2 h-1" value={job.completed} max={job.total} aria-label="Progress for {job.title}"></progress>
          {/if}
        </a>
      {:else}
        {#if activity.jobs.length}<p class="px-2 py-4 text-sm text-base-content/65">{query.trim() && !results && !searchFailed ? 'Searching…' : 'No matching conversations.'}</p>{/if}
      {/each}
    </div>
    </div>
    <div class="mt-3 border-t border-base-300 pt-2">
    <div class="flex items-center justify-between gap-2">
      <h2 class="flex items-center gap-1 text-sm font-semibold"><Cpu size={18} /> Model</h2>
      <span class="ml-auto flex items-center gap-1.5 text-sm" role="status">
        <span class="size-2 rounded-full {model?.status === 'ready' ? 'bg-success' : model?.status === 'starting' ? 'bg-warning motion-safe:animate-pulse' : 'bg-base-content/40'}"></span>
        {model ? labels[model.status] : disconnected ? 'Unavailable' : 'Checking…'}
      </span>
      <button class="btn btn-ghost btn-sm btn-square" disabled={checking} onclick={() => check()} aria-label="Refresh model status">
        <RefreshCw size={15} class={checking ? 'animate-spin' : ''} />
      </button>
    </div>
    {#if model}
      <p class="mb-1 text-xs font-medium [overflow-wrap:anywhere] lg:mt-2 lg:text-sm">{model.name} · {model.local ? 'Local' : 'Remote'}</p>
      <p class="mt-1 hidden text-xs text-base-content/65 [overflow-wrap:anywhere] lg:block">{model.endpoint}</p>
      {#if model.canStart}
        <button class="btn btn-soft btn-primary mt-3 w-full" disabled={checking} onclick={() => check(true)}>Start local model</button>
      {:else if model.status === 'starting'}
        <p class="mt-2 text-sm">Loading the model. This page will check again.</p>
      {:else if model.status !== 'ready'}
        <p class="mt-2 text-sm">Check the model and endpoint in the server configuration. No running model will be replaced.</p>
      {/if}
    {:else if disconnected}
      <p class="mt-2 text-sm">Check the connection to Orin and refresh.</p>
    {/if}
    </div>
  </aside>
  <div class="min-w-0">
    {#if id}
      {#key id}<JobDetail {id} {model} />{/key}
    {:else}
      {#key page.url.search}<Composer {model} />{/key}
    {/if}
  </div>
</div>
{/if}
