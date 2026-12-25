<script lang="ts">
  import { formatted } from '#lib/format.ts';
  let { text }: { text: string } = $props();
</script>

{#each formatted(text) as run}<span class={{'font-bold':run.bold,italic:run.italic}} style:color={run.color ? 'color-mix(in oklab, '+run.color+' 70%, var(--color-base-content))' : undefined}>{run.text}</span>{/each}
