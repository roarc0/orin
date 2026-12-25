<script lang="ts">
  import { tick } from 'svelte';
  import { invalidateAll } from '$app/navigation';
  import { ConnectError } from '@connectrpc/connect';
  import { timestampDate } from '@bufbuild/protobuf/wkt';
  import Download from '@lucide/svelte/icons/download';
  import Upload from '@lucide/svelte/icons/upload';
  import ArchiveRestore from '@lucide/svelte/icons/archive-arrow-up';
  import More from '@lucide/svelte/icons/ellipsis';
  import ShieldCheck from '@lucide/svelte/icons/shield-check';
  import Layers from '@lucide/svelte/icons/layers';
  import { TransferFormat, TransferScope, type PreviewRestoreResponse } from '$api/transfer/v1/transfer_pb.js';
  import { transferClient } from '#lib/api/client.ts';
  import { saveFile } from '#lib/download.ts';

  let { compact = false }: { compact?: boolean } = $props();
  let dialog: HTMLDialogElement;
  let jsonInput: HTMLInputElement;
  let ankiInput: HTMLInputElement;
  let busy = $state('');
  let error = $state('');
  let message = $state('');
  let preview = $state.raw<PreviewRestoreResponse>();
  let archive: Uint8Array;
  let filename = $state('');
  const scope = TransferScope.USER;

  function begin(action:string) {
    (document.activeElement as HTMLElement | null)?.blur();
    busy = action;
    error = '';
    message = '';
  }

  async function download(format: TransferFormat) {
    if (busy) return;
    const native = format === TransferFormat.NATIVE_JSON;
    begin(native ? 'Verifying backup…' : 'Exporting package…');
    try {
      const result = await transferClient.createExport({ format, scope });
      saveFile(result.data, result.fileName, native ? 'application/json' : 'application/zip');
      message = native ? 'Backup verified. Download started.' : 'Anki download started.';
    } catch {
      error = 'Export failed. Try again.';
    } finally { busy = ''; }
  }

  async function choose(input: HTMLInputElement, native: boolean) {
    const file = input.files?.[0];
    if (!file || busy) return;
    input.value = '';
    begin(native ? 'Checking backup…' : 'Importing package…');
    try {
      const data = new Uint8Array(await file.arrayBuffer());
      if (native) {
        preview = await transferClient.previewRestore({ data });
        archive = data;
        filename = file.name;
        await tick();
        dialog.showModal();
      } else {
        const res = await transferClient.createImport({ format:TransferFormat.ANKI_APKG, scope, data });
        message = `Imported ${res.decks} decks, ${res.notes} notes and ${res.cards} cards.`;
      }
    } catch (e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not read the file. Try another copy.';
    } finally { busy = ''; }
  }

  async function restore() {
    if (busy || !preview?.deckNames.length) return;
    begin('Restoring…');
    try {
      const res = await transferClient.createImport({ format:TransferFormat.NATIVE_JSON, scope, data:archive });
      message = `Restored ${res.decks} ${res.decks === 1 ? 'deck' : 'decks'} and ${res.cards} ${res.cards === 1 ? 'card' : 'cards'}.`;
      dialog.close();
      if (compact) await invalidateAll().catch(() => message += ' Refresh to see the new decks.');
    } catch {
      error = 'Could not confirm the restore. Check your decks before trying again.';
    } finally { busy = ''; }
  }
</script>

<input hidden aria-label="Orin backup file" type="file" accept=".json,application/json" bind:this={jsonInput} onchange={() => choose(jsonInput,true)} />
<input hidden aria-label="Anki package file" type="file" accept=".apkg,application/zip" bind:this={ankiInput} onchange={() => choose(ankiInput,false)} />

{#snippet backupActions()}
  <button class={compact ? 'btn btn-ghost btn-sm w-full justify-start' : 'btn btn-primary'} disabled={!!busy}
    onclick={() => download(TransferFormat.NATIVE_JSON)}><Download size={16}/>Back up library</button>
  <button class={compact ? 'btn btn-ghost btn-sm w-full justify-start' : 'btn btn-outline'} disabled={!!busy}
    onclick={() => jsonInput.click()}><ArchiveRestore size={16}/>Restore backup</button>
{/snippet}

{#if compact}
  <div class="dropdown dropdown-end">
    <button class="btn btn-square btn-ghost" aria-label="Library actions" title="Library actions" disabled={!!busy}>
      {#if busy}<span class="loading loading-spinner loading-sm"></span>{:else}<More size={20}/>{/if}
    </button>
    <div class="dropdown-content z-20 mt-2 w-52 rounded-xl border border-base-300 bg-base-100 p-1 shadow-lg">
      {@render backupActions()}
      <a class="btn btn-ghost btn-sm w-full justify-start" href="/transfer"><Upload size={16}/>Import from Anki</a>
    </div>
  </div>
{:else}
  <div class="grid items-stretch gap-4 md:grid-cols-2">
    <section class="surface flex min-w-0 flex-col gap-4 rounded-2xl p-5 shadow-none sm:p-6">
      <h2 class="flex items-center gap-2 text-lg font-semibold"><ShieldCheck size={21} class="text-primary"/>Orin backup</h2>
      <p class="text-sm leading-relaxed text-base-content/75">Save all decks, notes, schedules and review history in a verified JSON file. Keep the file private. It’s unencrypted.</p>
      <p class="mb-2 text-sm text-base-content/70">Preview a library or single-deck backup before restoring it as new decks.</p>
      <div class="mt-auto flex flex-wrap gap-2">{@render backupActions()}</div>
    </section>
    <section class="surface flex min-w-0 flex-col gap-4 rounded-2xl p-5 shadow-none sm:p-6">
      <h2 class="flex items-center gap-2 text-lg font-semibold"><Layers size={21} class="text-primary"/>Anki packages</h2>
      <p class="text-sm leading-relaxed text-base-content/75">Import an .apkg file from Anki or export your library as a package.</p>
      <p class="mb-2 text-sm text-base-content/70">Anki export includes basic and cloze cards with fresh schedules. Use an Orin backup to preserve progress and deck settings.</p>
      <div class="mt-auto flex flex-wrap gap-2">
        <button class="btn btn-soft btn-primary" disabled={!!busy} onclick={() => ankiInput.click()}><Upload size={16}/>Import package</button>
        <button class="btn btn-outline" disabled={!!busy} onclick={() => download(TransferFormat.ANKI_APKG)}><Download size={16}/>Export package</button>
      </div>
    </section>
  </div>
{/if}

{#if !preview && (busy || message || error)}
  <div class={compact ? 'toast toast-center toast-bottom z-40 mb-16 w-max max-w-full md:mb-0' : 'mt-4'}>
    <div class="alert {error ? 'alert-error' : 'bg-base-100'} text-sm" role={error ? 'alert' : 'status'}>
      <span>{busy || error || message}</span>
      {#if !busy}
        {#if message && !compact}<a class="link" href="/decks">View decks</a>{/if}
        <button class="btn btn-ghost btn-xs" onclick={() => { error = ''; message = ''; }}>Dismiss</button>
      {/if}
    </div>
  </div>
{/if}

<dialog class="modal" bind:this={dialog} aria-labelledby="restore-title" oncancel={e => busy && e.preventDefault()}
  onclose={() => { preview = undefined; archive = new Uint8Array(); error = ''; }}>
  {#if preview}
    <div class="modal-box space-y-5 rounded-2xl">
      <div>
        <h2 id="restore-title" class="text-xl font-semibold tracking-tight">Restore backup</h2>
        <p class="mt-1 break-all text-sm text-base-content/70">{filename}</p>
        <p class="mt-1 text-xs text-base-content/65">Orin v{preview.version}{preview.exportedAt ? ' · ' + timestampDate(preview.exportedAt).toLocaleString() : ''}</p>
      </div>
      <dl class="grid grid-cols-2 gap-3 rounded-xl bg-base-200 p-4 sm:grid-cols-4">
        {#each [['Decks',preview.deckNames.length],['Notes',preview.notes],['Cards',preview.cards],['Reviews',preview.reviews]] as [label,count]}
          <div class="flex flex-col-reverse">
            <dt class="text-xs text-base-content/70">{label}</dt>
            <dd class="text-xl font-semibold tabular-nums">{count.toLocaleString()}</dd>
          </div>
        {/each}
      </dl>
      {#if preview.retired}<p class="text-sm text-base-content/70">Also includes {preview.retired} retired {preview.retired === 1 ? 'card' : 'cards'}. These stay out of study sessions.</p>{/if}
      {#if preview.version === '1'}<p class="alert alert-warning text-sm">Older backups don’t include review history, flags or last review times.</p>{/if}
      {#if preview.deckNames.length}
        <ul class="max-h-36 divide-y divide-base-300 overflow-y-auto text-sm">
          {#each preview.deckNames as name}
            <li class="flex items-center gap-2 py-2 [overflow-wrap:anywhere]"><Layers size={15} class="shrink-0 text-base-content/55"/>{name}</li>
          {/each}
        </ul>
        <p class="text-sm leading-relaxed">This creates new decks. Existing decks stay unchanged. Matching names get a number, like “Spanish (2)”.</p>
      {:else}
        <p>This backup contains no decks.</p>
      {/if}
      {#if error}<p class="text-sm text-error" role="alert">{error}</p>{/if}
      <div class="flex flex-wrap justify-end gap-2">
        <button class="btn btn-ghost" disabled={!!busy} onclick={() => dialog.close()}>Cancel</button>
        <button class="btn btn-primary" disabled={!!busy || !preview.deckNames.length} onclick={restore}>
          {busy || 'Restore ' + preview.deckNames.length + (preview.deckNames.length === 1 ? ' deck' : ' decks')}
        </button>
      </div>
    </div>
  {/if}
</dialog>
