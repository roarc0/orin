<script lang="ts">
  import { onMount } from 'svelte';
  let { message, saving, revert, dismiss }: {
    message: string;
    saving: boolean;
    revert: () => void;
    dismiss: () => void;
  } = $props();

  onMount(() => {
    const timer = setTimeout(dismiss, 10000);
    return () => clearTimeout(timer);
  });
</script>

<div role="status" class="fixed inset-x-4 bottom-24 z-40 mx-auto flex max-w-md items-center gap-3 rounded-xl bg-neutral p-3 text-sm text-neutral-content shadow-lg md:bottom-6">
  <span class="flex-1 truncate">{message}</span>
  <button class="btn btn-sm" disabled={saving} onclick={revert}>Undo</button>
  <button aria-label="Dismiss" class="btn btn-sm btn-ghost" onclick={dismiss}>×</button>
</div>
