<script lang="ts">
  import Download from '@lucide/svelte/icons/download';
  import FileArchive from '@lucide/svelte/icons/file-archive';
  import Upload from '@lucide/svelte/icons/upload';
  import {
    TransferFormat,
    TransferScope,
  } from '$api/transfer/v1/transfer_pb.js';
  import { transferClient } from '#lib/api/client.ts';

  let {
    deckId = '',
    onimported,
  }: {
    deckId?: string;
    onimported?: () => Promise<void> | void;
  } = $props();

  let busy = $state(false);
  let importing = $state(false);
  let message = $state('');

  const scope = $derived(deckId ? TransferScope.DECK : TransferScope.USER);

  function saveFile(data: Uint8Array, fileName: string, contentType: string) {
    const blob = new Blob([data.slice()], { type: contentType });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = fileName;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  }

  async function exportFile(format: TransferFormat) {
    busy = true;
    message = '';
    try {
      const res = await transferClient.createExport({ format, scope, scopeId: deckId });
      const isPackage = format === TransferFormat.ANKI_APKG;
      const fallback = isPackage ? 'orin-export.apkg' : 'orin-export.json';
      saveFile(
        res.data,
        res.fileName || fallback,
        isPackage ? 'application/zip' : 'application/json',
      );
      message = `Exported ${res.fileName || fallback}.`;
    } catch (e: unknown) {
      message = e instanceof Error ? e.message : String(e);
    } finally {
      busy = false;
    }
  }

  async function importPackage(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    importing = true;
    message = '';
    try {
      const data = new Uint8Array(await file.arrayBuffer());
      const res = await transferClient.createImport({
        format: TransferFormat.ANKI_APKG,
        scope: TransferScope.USER,
        data,
      });
      message = `Imported ${res.decks} decks, ${res.notes} notes, ${res.cards} cards.`;
      await onimported?.();
    } catch (e: unknown) {
      message = e instanceof Error ? e.message : String(e);
    } finally {
      importing = false;
      input.value = '';
    }
  }
</script>

<section class="surface p-4 md:p-5">
  <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
    <div>
      <h2 class="flex items-center gap-2 text-lg font-semibold">
        <FileArchive size={20} />
        Import and export
      </h2>
      <p class="mt-1 text-sm leading-6 text-base-content/65">
        Export portable deck packages or import compatible basic front/back decks into Orin.
      </p>
    </div>
    <div class="flex flex-wrap gap-2">
      {#if !deckId}
        <label class={['btn btn-secondary', { 'btn-disabled': busy || importing }]}>
          <Upload size={18} />
          {importing ? 'Importing' : 'Import package'}
          <input class="hidden" type="file" accept=".apkg,application/zip" disabled={busy || importing} onchange={importPackage} />
        </label>
      {/if}
      <button class="btn btn-primary" type="button" disabled={busy || importing} onclick={() => exportFile(TransferFormat.ANKI_APKG)}>
        <Download size={18} />
        Export package
      </button>
      <button class="btn btn-outline" type="button" disabled={busy || importing} onclick={() => exportFile(TransferFormat.NATIVE_JSON)}>
        <Download size={18} />
        Export JSON
      </button>
    </div>
  </div>
  {#if message}
    <div class="alert mt-4 {message.includes('Imported') || message.includes('Exported') ? 'alert-success' : 'alert-error'}">
      <span>{message}</span>
    </div>
  {/if}
</section>
