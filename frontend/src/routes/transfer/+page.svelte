<script lang="ts">
  import PageHeader from '#lib/components/PageHeader.svelte';
  import TransferPanel from '#lib/components/TransferPanel.svelte';
</script>

<svelte:head><title>Backup and transfer | Orin</title></svelte:head>

<div class="space-y-6">
  <PageHeader eyebrow="Transfer" title="Backup and transfer"
    description="Save a copy of your library or bring decks into Orin." />
  <TransferPanel />
</div>
