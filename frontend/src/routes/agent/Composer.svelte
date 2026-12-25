<script lang="ts">
  import { goto } from '$app/navigation';
  import { agentClient } from '#lib/api/client.ts';
  import { refreshJobs } from '#lib/agent.svelte.ts';
  import type { Model } from '$api/agent/v1/agent_pb.js';
  import { ConnectError } from '@connectrpc/connect';
  import { limit, readFile, type Material } from './read.ts';
  import Globe from '@lucide/svelte/icons/globe';
  import FileText from '@lucide/svelte/icons/file-text';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import Upload from '@lucide/svelte/icons/upload';
  import X from '@lucide/svelte/icons/x';

  let { model }: { model: Model | null } = $props();
  let documents = $state(false);
  let title = $state('');
  let instructions = $state('');
  let pasted = $state('');
  let files = $state.raw<Material[]>([]);
  let search = $state(false);
  let target = $state(10);
  let busy = $state('');
  let error = $state('');
  const length = $derived(pasted.trim().length + files.reduce((n, file) => n + file.text.length, 0));
  const tooMany = $derived(files.length + Number(!!pasted.trim()) > 8);

  async function addFiles(input: HTMLInputElement) {
    const chosen = Array.from(input.files ?? []);
    input.value = '';
    error = '';
    try {
      for (const file of chosen) {
        if (files.length >= 8) throw Error('Choose up to eight files.');
        busy = 'Reading ' + file.name;
        const material = await readFile(file, progress => busy = progress);
        if (files.some(f => f.name === material.name && f.text === material.text)) continue;
        files = [...files, material];
      }
    } catch (e) {
      error = e instanceof Error ? e.message : 'Could not read file.';
    } finally {
      busy = '';
    }
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy || !model || model.status !== 'ready') return;
    busy = 'Saving job…';
    error = '';
    const materials = [...files];
    if (pasted.trim()) materials.push({ name: 'Pasted notes', text: pasted.trim() });
    try {
      const job = await agentClient.createJob({
        title: title.trim(), instructions, target, documents: documents ? materials : [],
        searchProvider: !documents && search ? model.searchProvider : "", endpoint: model.endpoint, model: model.name,
      });
      void refreshJobs();
      await goto('/agent?job=' + job.id);
    } catch (e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not start the job. Check your history before retrying.';
    } finally {
      busy = '';
    }
  }
</script>

<form class="surface rounded-2xl p-5 shadow-none sm:p-7" onsubmit={submit}>
  <fieldset class="grid min-w-0 gap-5" disabled={!!busy}>
    <div class="flex gap-1 rounded-xl bg-base-200 p-1" role="group" aria-label="Source">
      {#each [false, true] as fromFiles}
        <button type="button" class="btn flex-1 border-0 {documents === fromFiles ? 'bg-base-100 shadow-sm' : 'btn-ghost text-base-content/70'}"
          aria-pressed={documents === fromFiles} onclick={() => { documents = fromFiles; error = ''; }}>
          {#if fromFiles}<FileText size={17} /> Documents{:else}<Lightbulb size={17} /> Topic{/if}
        </button>
      {/each}
    </div>
    <label class="grid gap-2 text-sm font-medium">
      {documents ? 'Deck title' : 'What do you want to learn?'}
      <input class="input w-full text-base font-normal" required maxlength="140" bind:value={title}
        placeholder={documents ? 'e.g. Biology midterm' : 'e.g. Italian for ordering at a café'} />
    </label>
    {#if documents}
      <div class="grid gap-3">
        <label class="relative grid cursor-pointer justify-items-center gap-1 rounded-xl border border-dashed border-primary/40 bg-primary/5 p-5 text-sm focus-within:ring-2 focus-within:ring-primary">
          <Upload size={20} class="mb-1 text-primary" />
          <span class="font-semibold">Choose files or drop them here</span>
          <span class="text-center text-xs text-base-content/70">PDF, TXT, Markdown or CSV · 20 MB per file</span>
          <input type="file" aria-label="Choose files" class="absolute inset-0 size-full cursor-pointer opacity-0" multiple accept=".pdf,.md,.csv,.txt"
            onchange={e => addFiles(e.currentTarget)} />
        </label>
        {#each files as file, i}
          <div class="flex min-w-0 items-center gap-2 text-sm">
            <FileText size={16} /><span class="min-w-0 flex-1 truncate">{file.name}</span>
            <button type="button" class="btn btn-ghost btn-sm" aria-label="Remove {file.name}" onclick={() => files = files.filter(f => f !== file)}><X size={16} /></button>
          </div>
        {/each}
        <textarea bind:value={pasted} class="textarea w-full" aria-label="Pasted notes" placeholder="Or paste your notes here"></textarea>
        <p class="text-xs {length > limit || tooMany ? 'text-error' : 'text-base-content/65'}">
          {length.toLocaleString()} / 240,000 characters · Up to eight sources, including pasted notes
        </p>
      </div>
    {:else}
      <label class="flex items-start gap-3 text-sm">
        <input type="checkbox" class="checkbox checkbox-sm checkbox-primary mt-0.5" bind:checked={search} />
        <span>
          <span class="flex items-center gap-1.5 font-medium"><Globe size={15} /> Include web search</span>
          <span class="mt-1 block text-base-content/70">Only the topic goes to {model?.searchProvider ?? 'the search provider'}. You can review the links.</span>
        </span>
      </label>
    {/if}
    <label class="grid gap-2 text-sm">
      <span class="font-medium">Instructions <span class="font-normal text-base-content/60">(optional)</span></span>
      <textarea class="textarea min-h-24 w-full" bind:value={instructions} maxlength="2000"
        placeholder={documents ? 'Focus on key definitions and common mistakes.' : 'For beginners. English on the front, Italian and a short example on the back.'}></textarea>
    </label>
    <div class="flex flex-wrap items-center justify-between gap-3">
      <span class="text-sm font-medium">Card target</span>
      <div class="flex gap-1.5" role="group" aria-label="Card target">
        {#each [5, 10, 20, 40] as n}
          <button type="button" aria-pressed={target === n} class="btn h-9 min-w-11 px-2 {target === n ? 'btn-primary btn-soft' : 'btn-ghost'}" onclick={() => target = n}>{n}</button>
        {/each}
      </div>
    </div>
    <div class="border-t border-base-300 pt-5">
      <p class="mb-4 text-sm text-base-content/70">
        {#if model?.local}Uses the local model on this computer.{:else if model}Sends your input to {model.endpoint}.{/if}
        {#if documents} Orin saves extracted text until each section is summarized.{/if}
        You’ll review the cards before adding them.
      </p>
      <button class="btn btn-primary min-h-12 w-full" disabled={!!busy || !title.trim() || model?.status !== 'ready' || (documents && (!length || length > limit || tooMany))}>
        {#if busy}<span class="loading loading-spinner loading-sm"></span><span class="truncate">{busy}</span>{:else}<Sparkles size={18} /> Generate draft{/if}
      </button>
      {#if error}<p role="alert" class="mt-3 text-sm text-error">{error}</p>{/if}
    </div>
  </fieldset>
</form>
