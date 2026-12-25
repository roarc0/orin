<script lang="ts">
  import CardText from '#lib/components/CardText.svelte';
  import { promptParts } from '#lib/cloze.ts';
  let { text, active, revealed = false }: { text: string; active?: number; revealed?: boolean } = $props();
</script>

{#each promptParts(text, active) as part}
  {#if part.hidden}
    <mark class="rounded-md bg-primary/10 px-1.5 font-semibold text-primary"><CardText text={revealed ? part.text : '[' + (part.hint || '…') + ']'}/></mark>
  {:else}
    <CardText text={part.text}/>
  {/if}
{/each}
