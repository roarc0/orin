<script lang="ts">
  let {
    eyebrow = '',
    title,
    description = '',
    actions,
  }: {
    eyebrow?: string;
    title: string;
    description?: string;
    actions?: import('svelte').Snippet;
  } = $props();
</script>

<header class="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
  <div class="max-w-3xl">
    {#if eyebrow}
      <p class="text-xs font-semibold uppercase tracking-wide text-primary">{eyebrow}</p>
    {/if}
    <h1 class="mt-1 text-3xl font-semibold text-base-content md:text-4xl">{title}</h1>
    {#if description}
      <p class="mt-2 text-sm leading-6 text-base-content/70 md:text-base">{description}</p>
    {/if}
  </div>
  {#if actions}
    <div class="flex flex-wrap items-center gap-2">
      {@render actions()}
    </div>
  {/if}
</header>
