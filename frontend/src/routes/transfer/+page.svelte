<script lang="ts">
  import { onMount } from 'svelte';
  import { timestampDate } from '@bufbuild/protobuf/wkt';
  import { transferClient } from '#lib/api/client.ts';
  import PageHeader from '#lib/components/PageHeader.svelte';
  import TransferPanel from '#lib/components/TransferPanel.svelte';

  let status = $state('');
  let warning = $state(false);
  async function checkBackup() {
    status = 'Checking server backups…';
    warning = false;
    try {
      const { verifiedAt } = await transferClient.backupStatus({});
      const date = verifiedAt && timestampDate(verifiedAt);
      warning = !date || Date.now() - date.getTime() > 48 * 3600000;
      status = date ? (warning ? 'Backup overdue · ' : '') + 'Last verified server backup · ' + date.toLocaleString()
        : 'No verified server backup yet';
    } catch {
      warning = true;
      status = 'Could not check server backups';
    }
  }
  onMount(() => { void checkBackup(); });
</script>

<svelte:head><title>Backup and transfer | Orin</title></svelte:head>

<div class="space-y-6">
  <PageHeader eyebrow="Transfer" title="Backup and transfer"
    description="Save a copy of your library or bring decks into Orin." />
  <TransferPanel />
  <div class="text-sm">
    <span role="status" class="font-medium">{status}</span>
    {#if warning}<button class="link ml-2" onclick={checkBackup}>Check again</button>{/if}
    <p class="mt-1 text-base-content/70">Server backups stay on this server. Keep a downloaded copy somewhere safe.</p>
  </div>
</div>
