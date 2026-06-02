<script lang="ts">
  import Plus from '@lucide/svelte/icons/plus';

  let {
    onsubmit,
    busy = false,
  }: {
    onsubmit: (values: { name: string; description: string }) => Promise<void> | void;
    busy?: boolean;
  } = $props();

  let name = $state('');
  let description = $state('');

  async function submit() {
    if (!name.trim()) return;
    await onsubmit({ name: name.trim(), description: description.trim() });
    name = '';
    description = '';
  }
</script>

<form id="new-deck" class="surface p-4 md:p-5" onsubmit={(event) => { event.preventDefault(); void submit(); }}>
  <div class="grid gap-3 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)_auto] lg:items-end">
    <div class="grid gap-2">
      <label class="text-sm font-medium text-base-content/70" for="new-deck-name">Deck name</label>
      <input id="new-deck-name" class="input input-bordered w-full" placeholder="Core concepts" bind:value={name} />
    </div>
    <div class="grid gap-2">
      <label class="text-sm font-medium text-base-content/70" for="new-deck-description">Description</label>
      <input
        id="new-deck-description"
        class="input input-bordered w-full"
        placeholder="Key ideas, definitions, and examples"
        bind:value={description}
      />
    </div>
    <button class="btn btn-primary" type="submit" disabled={busy || !name.trim()}>
      <Plus size={18} />
      {busy ? 'Creating' : 'New deck'}
    </button>
  </div>
</form>
