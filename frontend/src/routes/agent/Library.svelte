<script lang="ts">
  import { onMount } from 'svelte';
  import FileText from '@lucide/svelte/icons/file-text';
  import Trash from '@lucide/svelte/icons/trash';
  import X from '@lucide/svelte/icons/x';
  import Plus from '@lucide/svelte/icons/plus';
  import { agentClient } from '#lib/api/client.ts';
  import type { Document as Saved } from '$api/agent/v1/agent_pb.js';

  let { use, remove, attached, disabled }: { use: (doc: Saved) => void; remove: (id:string) => void; attached: string[]; disabled: boolean } = $props();
  let search = $state('');
  let docs = $state.raw<Saved[]>([]);
  let preview = $state.raw<Saved | null>(null);
  let dialog: HTMLDialogElement;
  let confirm = $state(false);
  let busy = $state(false);
  let error = $state('');

  async function load() {
    try {
      error = '';
      docs = (await agentClient.listDocuments({})).documents;
    } catch { error = 'Could not load saved documents.'; }
  }

  async function open(id:string) {
    error = '';
    confirm = false;
    busy = true;
    try {
      preview = await agentClient.getDocument({id});
      dialog.showModal();
    } catch { error = 'Could not open this document.'; }
    finally { busy = false; }
  }

  async function discard(id:string) {
    busy = true;
    try {
      await agentClient.deleteDocument({id});
      remove(id);
      docs = docs.filter(doc => doc.id !== id);
      dialog.close();
    } catch { error = 'Could not delete the document.'; }
    finally { busy = false; }
  }

  onMount(() => { void load(); });
</script>

<section class="mt-8">
  <h2 class="mb-3 text-lg font-semibold">Documents</h2>
  {#if error}<p class="mb-2 text-sm text-error">{error} <button class="link" onclick={load}>Refresh</button></p>{/if}
  {#if docs.length}
    <input class="input input-sm mb-3 w-full" type="search" placeholder="Find a document" aria-label="Find a document" bind:value={search}/>
    <div class="surface divide-y divide-base-300 rounded-2xl px-4 shadow-none">
      {#each docs.filter(d => d.name.toLowerCase().includes(search.trim().toLowerCase())) as doc (doc.id)}
        <div class="flex items-center gap-3 py-3">
          <FileText size={18} class="shrink-0 text-primary"/>
          <button class="min-w-0 flex-1 text-left" disabled={busy} onclick={() => open(doc.id)}>
            <span class="block truncate text-sm font-medium hover:underline">{doc.name}</span>
            <span class="text-xs text-base-content/65">{doc.characters.toLocaleString()} characters · {doc.analyzed ? 'View summaries' : 'View text'}</span>
          </button>
          <button class="btn btn-sm btn-ghost" disabled={busy || disabled} onclick={() => attached.includes(doc.id) ? remove(doc.id) : use(doc)}>
            {#if attached.includes(doc.id)}<X size={15}/> Remove{:else}<Plus size={15}/> Use{/if}
          </button>
        </div>
      {:else}
        <p class="py-4 text-sm">No matching documents.</p>
      {/each}
    </div>
  {:else}
    <p class="text-sm leading-relaxed text-base-content/65">Attach a PDF, text, Markdown or CSV file to your request. You can reuse its text and summaries here.</p>
  {/if}
</section>

<dialog class="modal" bind:this={dialog} aria-label="Saved document" onclose={() => preview = null}>
  <div class="modal-box max-w-2xl space-y-4 rounded-2xl">
    {#if preview}
      <div class="flex items-start justify-between gap-3">
        <h2 class="min-w-0 text-lg font-semibold [overflow-wrap:anywhere]">{preview.name}</h2>
        <button class="btn btn-ghost btn-square btn-sm" aria-label="Close preview" onclick={() => dialog.close()}><X size={16}/></button>
      </div>
      {#each preview.summaries as part}
        <div class="text-sm leading-relaxed [overflow-wrap:anywhere]"><strong>{part.name}</strong><p class="mt-1 whitespace-pre-wrap">{part.summary}</p></div>
      {/each}
      <details open={!preview.summaries.length} class="text-sm">
        <summary class="cursor-pointer font-medium">Extracted text</summary>
        <p dir="auto" class="mt-3 max-h-72 overflow-auto whitespace-pre-wrap [overflow-wrap:anywhere]">{preview.text}</p>
      </details>
      {#if error}<p role="alert" class="text-sm text-error">{error}</p>{/if}
      {#if confirm}
        <p class="text-sm">Delete the text and summaries from Documents? Existing jobs and decks keep their copies.</p>
        <button class="btn btn-error" disabled={busy} onclick={() => preview && discard(preview.id)}>Delete document</button>
        <button class="btn btn-ghost" onclick={() => confirm = false}>Keep</button>
      {:else}
        <div class="flex flex-wrap justify-between gap-2">
          <button class="btn btn-ghost" onclick={() => confirm = true}><Trash size={15}/>Delete</button>
          <button class="btn btn-primary" disabled={disabled} onclick={() => { if(preview) use(preview); dialog.close(); }}>Use document</button>
        </div>
      {/if}
    {/if}
  </div>
</dialog>
