<script lang="ts">
  import { invalidateAll } from '$app/navigation';
  import Download from '@lucide/svelte/icons/download';
  import Upload from '@lucide/svelte/icons/upload';
  import PageHeader from '#lib/components/PageHeader.svelte';
  import TransferPanel from '#lib/components/TransferPanel.svelte';
</script>

<svelte:head>
  <title>Import/Export | Orin</title>
</svelte:head>

<div class="space-y-6">
  <PageHeader
    eyebrow="Transfer"
    title="Import/Export"
    description="Move decks in and out of Orin using portable deck packages or the native JSON backup format."
  />

  <section class="grid gap-4 md:grid-cols-2">
    <div class="metric-card">
      <div class="flex items-start gap-3">
        <div class="rounded-box bg-primary/10 p-2 text-primary">
          <Download size={20} />
        </div>
        <div>
          <h2 class="font-semibold">Export</h2>
          <p class="mt-1 text-sm leading-6 text-base-content/65">
            Save your full collection as a deck package or native JSON file.
          </p>
        </div>
      </div>
    </div>
    <div class="metric-card">
      <div class="flex items-start gap-3">
        <div class="rounded-box bg-secondary/10 p-2 text-secondary">
          <Upload size={20} />
        </div>
        <div>
          <h2 class="font-semibold">Import</h2>
          <p class="mt-1 text-sm leading-6 text-base-content/65">
            Bring compatible basic front/back deck packages into Orin.
          </p>
        </div>
      </div>
    </div>
  </section>

  <TransferPanel onimported={invalidateAll} />
</div>
