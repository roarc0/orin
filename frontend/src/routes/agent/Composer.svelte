<script lang="ts">
  import { Progress } from '#lib/progress.svelte.ts';
  import { onMount, untrack } from 'svelte';
  import { page } from '$app/state';
  import { goto } from '$app/navigation';
  import { agentClient, deckClient } from '#lib/api/client.ts';
  import { refreshJobs } from '#lib/agent.svelte.ts';
  import type { Model, Document as Saved } from '$api/agent/v1/agent_pb.js';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { ConnectError } from '@connectrpc/connect';
  import { limit, readFile, type Material } from './read.ts';
  import Globe from '@lucide/svelte/icons/globe';
  import Paperclip from '@lucide/svelte/icons/paperclip';
  import FileText from '@lucide/svelte/icons/file-text';
  import ArrowUp from '@lucide/svelte/icons/arrow-up';
  import Layers from '@lucide/svelte/icons/layers';
  import X from '@lucide/svelte/icons/x';
  import TemplatePicker from '#lib/components/TemplatePicker.svelte';
  import {layoutOf} from '#lib/templates.ts';
  import Library from './Library.svelte';

  let { model, initial = '' }: { model: Model | null; initial?: string } = $props();
  const audit = $derived(!initial && page.url.searchParams.get('audit')==='1');
  let prompt = $state(untrack(() => initial));
  let decks = $state.raw<Deck[]>([]);
  let files = $state.raw<(Material & {id?: string; characters?: number})[]>([]);
  let search = $state(false);
  let planFirst=$state(false);
  let cloze=$state(false);
  let layout=$state('');
  const weakOnly=$derived(audit && page.url.searchParams.get('weak')==='1');
  let difficulty=$state('');
  let busy = $state('');
  let error = $state('');
  let override = $state<string | null>(null);
  let loading = $state(true);
  let input = $state<HTMLInputElement>();
  const length = $derived(files.reduce((n, file) => n + (file.characters || file.text.length), 0));
  const destination = $derived.by(() => {
    if (override !== null) return override;
    const param = page.url.searchParams.get('deck');
    if (param) return param;
    if (!model?.local || !/\b(deck|cards?|improve|update|edit|add)\b/i.test(prompt)) return '';
    const words = ' ' + prompt.toLowerCase().replace(/[^\p{L}\p{N}]+/gu,' ') + ' ';
    const matches = decks.filter(d => d.name.length >= 3 && words.includes(' ' + d.name.toLowerCase() + ' '));
    return matches.length === 1 ? matches[0].id : '';
  });
  const selected = $derived(decks.find(d => d.id === destination));

  const sync=new Progress('composer');
  let loaded=$state(false);
  $effect(()=>{
    if(loaded && !audit) sync.save(prompt?JSON.stringify({prompt,layout,cloze}):'');
  });
  onMount(() => {
    if(!initial && !audit && !page.url.searchParams.has('deck')){
      void sync.load().then(payload=>{
        const saved=JSON.parse(payload || '{}');
        const text=saved.prompt;
        if(!prompt){layout=layoutOf(saved.layout)?saved.layout:'';cloze=saved.cloze===true}
        if(!prompt && typeof text==='string') prompt=text;
        loaded=true;
      });
    }
    deckClient.listDecks({}).then(r => decks = r.decks).catch(() => error = 'Could not load decks. Refresh to try again.').finally(() => loading = false);
  });

  let requestBox=$state<HTMLTextAreaElement>()!;
  function excerpt(name:string,text:string) {
    if(files.length>=8 || length+text.length>limit) return false;
    search=false;
    files=[...files,{name,text}];
    if(!prompt.trim()) prompt='Create focused flashcards from the attached passage.';
    requestAnimationFrame(()=>requestBox.focus());
    return true;
  }

  function use(doc: Saved) {
    if (files.some(f => f.id === doc.id)) return;
    if (files.length >= 8) { error = 'Choose up to eight documents.'; return; }
    if(!planFirst) search = false;
    files = [...files, { id:doc.id, text:'', name:doc.name, characters:doc.characters }];
  }

  async function addFiles(chosen: File[]) {
    if (input) input.value = '';
    error = '';
    try {
      for (const file of chosen) {
        if (files.length >= 8) throw Error('Choose up to eight documents.');
        busy = 'Reading ' + file.name;
        const material = await readFile(file, progress => busy = progress);
        if (files.some(f => f.name === material.name && f.text === material.text)) continue;
        if(!planFirst) search = false;
        files = [...files, material];
      }
    } catch (e) {
      error = e instanceof Error ? e.message : 'Could not read file.';
    } finally { busy = ''; }
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy || !model || model.status !== 'ready' || (audit ? !selected : !prompt.trim()) || loading || (destination && !selected)) return;
    busy = 'Saving request…';
    error = '';
    try {
      const job = await agentClient.createJob({
        audit, weakOnly,layout:audit||cloze?"":layout, planFirst, cloze, difficulty, prompt:audit?"":prompt.trim(), destination, documents:files.map(({id,name,text}) => ({id,name,text})),
        searchProvider: search ? model.searchProvider : '', endpoint:model.endpoint, model:model.name,
      });
      if(loaded){prompt='';sync.save('',0)}
      void refreshJobs();
      await goto('/agent?job=' + job.id);
    } catch (e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not start. Check your history before retrying.';
    } finally { busy = ''; }
  }
</script>

<form class="surface rounded-2xl p-4 shadow-none focus-within:border-primary/50 sm:p-5" onsubmit={submit}
  ondragover={e => { if (e.dataTransfer?.types.includes('Files')) e.preventDefault(); }}
  ondrop={e => { if (e.dataTransfer?.files.length) {e.preventDefault(); if (!busy && !audit) void addFiles([...e.dataTransfer.files]);} }}>
  <fieldset class="min-w-0" disabled={!!busy}>
    {#if audit}
      <h2 class="text-xl font-semibold">Audit {selected?.name ?? 'deck'}</h2>
      <p class="my-3 text-sm leading-relaxed">{weakOnly?'Rewrite active cards with repeated misses. Check selected notes for':'Check every note for'} answers on the front, confusing questions, duplicates, possible outdated facts and gaps. Review each proposed fix before saving. Cloze and image cards get text-only checks.</p>
      <p class="mb-5 text-sm text-base-content/70">This sends the deck description, note text and a marker for repeated misses in batches to {model?.name ?? 'the configured model'}. The audit can run in the background.</p>
      <div class="flex items-center gap-3">
        <button class="btn btn-primary" disabled={!!busy || !selected?.cardCount || model?.status!=='ready'}>Start audit</button>
        <a href="/decks/{destination}" class="btn btn-ghost">Cancel</a>
      </div>
    {:else}
    <textarea class="block min-h-32 w-full resize-y bg-transparent p-1 text-base outline-none placeholder:text-base-content/50"
      bind:this={requestBox} aria-label="Request" maxlength="4000" required bind:value={prompt}
      placeholder="What should we study? Try “Teach me everyday Hebrew with pronunciation and short examples.”"
      onkeydown={e => { if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) e.currentTarget.form?.requestSubmit(); }}></textarea>
    {#if sync.warning}<p role="status" class="text-sm">{sync.warning}</p>
    {:else if sync.status}<p class="mb-2 text-xs text-base-content/65">Request text · {sync.status}</p>{/if}
    <div class="mb-3 flex flex-wrap items-center gap-2 text-sm">
      <label class="flex items-center gap-2 rounded-full bg-base-200 px-3 py-1.5"><input type="checkbox" class="checkbox checkbox-xs checkbox-primary" bind:checked={planFirst} onchange={e=>{if(!e.currentTarget.checked && files.length) search=false}}/>Plan first</label>
      {#if !cloze}<TemplatePicker bind:raw={layout} designer={false}/>{/if}
      {#if !layout}<label class="flex items-center gap-2 rounded-full bg-base-200 px-3 py-1.5"><input type="checkbox" class="checkbox checkbox-xs" bind:checked={cloze}/>Cloze</label>{/if}
      <select class="select select-sm w-auto rounded-full border-none bg-base-200" aria-label="Difficulty" bind:value={difficulty}>
        <option value="">Auto level</option><option value="beginner">Beginner</option><option value="intermediate">Intermediate</option><option value="advanced">Advanced</option>
      </select>
    </div>
    {#if layout}<p class="mb-2 text-xs">Creates new notes with {layoutOf(layout)?.fields.map(f=>f.label).join(', ')}. Existing notes stay unchanged.</p>{/if}
    {#if planFirst}<p class="mb-2 text-xs text-base-content/70">Edit and approve the outline before research or drafting. You can combine documents and web search.</p>{/if}
    {#each files as file}
      <div class="mb-2 flex min-w-0 items-center gap-2 rounded-lg bg-base-200 px-2 text-sm">
        <FileText size={16} /><span class="min-w-0 flex-1 truncate">{file.name}</span>
        <button type="button" class="btn btn-ghost btn-sm btn-square" aria-label="Remove {file.name}" onclick={() => files = files.filter(f => f !== file)}><X size={15}/></button>
      </div>
    {/each}
    <div class="flex flex-wrap items-center gap-1 border-t border-base-300 pt-3">
      <input hidden type="file" aria-label="Choose files" bind:this={input} multiple accept=".pdf,.docx,.pptx,.png,.jpg,.jpeg,.md,.csv,.txt" onchange={() => addFiles(Array.from(input?.files ?? []))} />
      <button type="button" class="btn btn-ghost btn-sm rounded-full" title="PDF, DOCX, PPTX, PNG, JPG, TXT, Markdown or CSV · English OCR · 20 MB each" onclick={() => input?.click()}><Paperclip size={15}/>Attach</button>
      <button type="button" class="btn btn-sm rounded-full {search ? 'btn-primary btn-soft' : 'btn-ghost'}" disabled={!!files.length && !planFirst}
        aria-pressed={search} title="Include web search" onclick={() => search = !search}><Globe size={15}/> Web</button>
      <label class="relative flex min-w-0 items-center">
        <Layers class="pointer-events-none absolute left-2 z-10 text-base-content/70" size={15}/>
        <select class="select select-sm max-w-40 rounded-full border-none bg-base-200 pl-7 shadow-none" aria-label="Destination deck"
          value={destination} onchange={e => override = e.currentTarget.value}>
          <option value="">New deck</option>
          {#each decks as d}<option value={d.id}>{d.name}</option>{/each}
        </select>
      </label>
      <button class="btn btn-primary btn-circle ml-auto" aria-label="Send request" title="Send request"
        disabled={loading || !!busy || !prompt.trim() || model?.status !== 'ready' || length > limit || (!!destination && !selected)}>
        {#if busy}<span class="loading loading-spinner loading-sm"></span>{:else}<ArrowUp size={20} />{/if}
      </button>
    </div>
    {/if}
  </fieldset>
  {#if busy}<p class="mt-2 truncate text-sm" role="status">{busy}</p>{/if}
  {#if selected && !audit}
    <p class="mt-3 text-sm text-base-content/75 [overflow-wrap:anywhere]">Proposing changes to <strong>{selected.name}</strong>. {selected.cardCount ? 'Uses up to 40 recent basic cards.' : ''}</p>
  {:else if !selected && destination && !loading}<p class="mt-2 text-sm text-error">Choose an available deck.</p>{/if}
  {#if files.length}
    <p class="mt-2 text-xs {length > limit ? 'text-error' : 'text-base-content/70'}">{length.toLocaleString()} / 240,000 characters · Extracted text and summaries stay in Documents until deleted. {search?'Approve the public query before search.':'Web is off.'}</p>
  {:else if search}
    <p class="mt-2 text-xs text-base-content/70">A short query based on your request goes to {model?.searchProvider}. Leave out private information.</p>
  {/if}
  {#if model && !model.local}<p class="mt-2 text-sm text-base-content/75">Sends the request and selected material to {model.endpoint}.</p>{/if}
  {#if error}<p role="alert" class="mt-3 text-sm text-error">{error}</p>{/if}
</form>

{#if !initial && !audit}
  <p class="mt-3 px-1 text-sm text-base-content/65">Review and refine every proposal before saving it.</p>
  <Library {model} {excerpt} {use} attached={files.flatMap(f => f.id ? [f.id] : [])} disabled={!!busy}
    remove={id => files = files.filter(f => f.id !== id)} />
{/if}
