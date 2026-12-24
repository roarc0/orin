<script lang="ts">
  import ArrowRight from '@lucide/svelte/icons/arrow-right';

  let { due, onDark = false }: { due: number; onDark?: boolean } = $props();
  const primary = $derived(onDark ? 'border-0 bg-white text-blue-900 shadow-none hover:bg-blue-50' : 'btn-primary');
</script>

{#if due > 10}
  <a class="btn {primary}" href="/review?session=quick">Study 10 <ArrowRight size={17} /></a>
  <a class="btn btn-ghost {onDark ? 'hover:bg-white/10' : ''}" href="/review?session=all">Review all {due}</a>
{:else}
  <a class="btn {primary}" href="/review?session=all">Start studying <ArrowRight size={17} /></a>
{/if}
