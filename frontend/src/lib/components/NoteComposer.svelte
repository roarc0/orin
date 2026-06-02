<script lang="ts">
  import { Plus } from '@lucide/svelte';

  let {
    onsubmit,
    adding = false,
  }: {
    onsubmit: (front: string, back: string) => Promise<void> | void;
    adding?: boolean;
  } = $props();

  let front = $state('');
  let back = $state('');

  async function submit() {
    if (!front.trim() || !back.trim()) return;
    await onsubmit(front.trim(), back.trim());
    front = '';
    back = '';
  }
</script>

<form class="surface p-4 md:p-5" onsubmit={(event) => { event.preventDefault(); void submit(); }}>
  <div class="grid gap-4 lg:grid-cols-2">
    <div class="grid gap-2">
      <label class="text-sm font-medium text-base-content/70" for="new-card-front">Front</label>
      <textarea
        id="new-card-front"
        class="textarea textarea-bordered min-h-32 w-full resize-y"
        placeholder="Question, prompt, or term"
        bind:value={front}
      ></textarea>
    </div>
    <div class="grid gap-2">
      <label class="text-sm font-medium text-base-content/70" for="new-card-back">Back</label>
      <textarea
        id="new-card-back"
        class="textarea textarea-bordered min-h-32 w-full resize-y"
        placeholder="Answer, explanation, or detail"
        bind:value={back}
      ></textarea>
    </div>
  </div>
  <div class="mt-4 flex justify-end">
    <button class="btn btn-primary" type="submit" disabled={adding || !front.trim() || !back.trim()}>
      <Plus size={18} />
      {adding ? 'Adding' : 'Add card'}
    </button>
  </div>
</form>
