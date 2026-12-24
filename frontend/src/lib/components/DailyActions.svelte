<script lang="ts">
  import ArrowRight from '@lucide/svelte/icons/arrow-right';

  let { due }: { due: number } = $props();
</script>

{#if due > 10}
  <a class="btn btn-primary px-5" href="/review?session=quick">Study 10 <ArrowRight size={17} /></a>
  <a class="btn btn-ghost text-base-content" href="/review?session=all">Review all {due}</a>
{:else}
  <a class="btn btn-primary px-5" href="/review?session=all">Start studying <ArrowRight size={17} /></a>
{/if}
