<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/state';
  import { agentClient } from '#lib/api/client.ts';
  import type { Model } from '$api/agent/v1/agent_pb.js';
  import { activity, isActive, refreshJobs } from '#lib/agent.svelte.ts';
  import Plus from '@lucide/svelte/icons/plus';
  import Cpu from '@lucide/svelte/icons/cpu';
  import RefreshCw from '@lucide/svelte/icons/refresh-cw';
  import History from '@lucide/svelte/icons/rotate-ccw-clock';
  import Composer from './Composer.svelte';
  import JobDetail from './JobDetail.svelte';

  const id = $derived(page.url.searchParams.get('job'));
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

<svelte:head><title>Deck builder | Orin</title></svelte:head>

<header class="mb-4 flex flex-wrap items-center justify-between gap-3 lg:mb-6">
  <div>
    <h1 class="text-xl font-semibold tracking-tight sm:text-3xl">Deck builder</h1>
    <p class={["mt-1 text-base-content/70", { "max-lg:hidden":id }]}>Create a deck or improve one you already study.</p>
  </div>
  {#if id}<a class="btn btn-primary btn-sm sm:btn-md" href="/agent"><Plus size={16} /> New request</a>{/if}
</header>

<div class="workspace grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_20rem] lg:gap-6">
  <aside class="surface min-w-0 rounded-2xl px-4 py-2 shadow-none lg:col-start-2 lg:row-start-1 lg:p-5">
    <div class="flex items-center justify-between gap-2">
      <h2 class="flex items-center gap-2 font-semibold"><Cpu size={18} /> Model</h2>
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
  </aside>

  <div class="min-w-0 lg:col-start-1 lg:row-span-3 lg:row-start-1">
    {#if id}
      {#key id}<JobDetail {id} {model} />{/key}
    {:else}
      <Composer {model} />
    {/if}
  </div>

  <aside class="surface min-w-0 rounded-2xl p-4 shadow-none sm:p-5 lg:col-start-2 lg:row-start-2">
    <h2 class="mb-3 flex items-center gap-2 font-semibold"><History size={18} /> History</h2>
    {#if activity.failed}
      <p class="text-sm" role="alert">History unavailable. <button class="link" onclick={refreshJobs}>Retry</button></p>
    {:else if activity.loading}
      <span class="loading loading-spinner loading-sm"></span>
    {:else if !activity.jobs.length}
      <p class="text-sm leading-relaxed text-base-content/65">Your drafts will appear here. You can leave while they run and come back later.</p>
    {/if}
    <div class="max-h-[55vh] space-y-1 overflow-y-auto">
      {#each activity.jobs as job (job.id)}
        <a href="/agent?job={job.id}" class="block rounded-xl p-3 hover:bg-base-200 aria-[current=page]:bg-primary/10"
          aria-current={job.id === id ? 'page' : undefined}>
          <p class="truncate text-sm font-semibold">{job.title}</p>
          <div class="mt-1 flex justify-between gap-2 text-xs text-base-content/75">
            <span>{isActive(job) ? job.completed + ' of ' + job.total + ' steps' : job.status === 'ready' ? (job.reviewed ? 'Reviewed' : 'Ready to review') : job.status}</span>
            <time datetime={job.createdAt}>{new Date(job.createdAt).toLocaleDateString(undefined,{month:'short',day:'numeric'})}</time>
          </div>
          {#if isActive(job)}
            <progress class="progress progress-primary mt-2 h-1" value={job.completed} max={job.total} aria-label="Progress for {job.title}"></progress>
          {/if}
        </a>
      {/each}
    </div>
  </aside>
</div>

<style>
  @media (max-width: 1023px) {
    .workspace:has(:global(.proposal)) > div { grid-row: 1; }
  }
  @media (min-width: 1024px) {
    .workspace:has(:global(.proposal)) {
      grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
    }
    .workspace:has(:global(.proposal)) > div {
      grid-area: 1 / 1 / 2 / -1;
    }
    .workspace:has(:global(.proposal)) > aside:first-child { grid-area: 2 / 1; }
  }
</style>
