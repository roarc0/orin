<script lang="ts">
  import BookOpen from '@lucide/svelte/icons/book-open';
import CheckCircle2 from '@lucide/svelte/icons/check-circle-2';
import Layers3 from '@lucide/svelte/icons/layers-3';

  type EmptyIcon = 'book' | 'check' | 'layers';

  let {
    icon,
    title,
    description,
    actions,
  }: {
    icon?: EmptyIcon;
    title: string;
    description: string;
    actions?: import('svelte').Snippet;
  } = $props();
</script>

<section class="surface flex min-h-64 flex-col items-center justify-center px-6 py-12 text-center">
  {#if icon}
    <div class="mb-4 rounded-full bg-primary/10 p-3 text-primary">
      {#if icon === 'book'}
        <BookOpen size={28} />
      {:else if icon === 'check'}
        <CheckCircle2 size={28} />
      {:else if icon === 'layers'}
        <Layers3 size={28} />
      {/if}
    </div>
  {/if}
  <h2 class="text-xl font-semibold">{title}</h2>
  <p class="mt-2 max-w-md text-sm leading-6 text-base-content/65">{description}</p>
  {#if actions}
    <div class="mt-6 flex flex-wrap justify-center gap-2">
      {@render actions()}
    </div>
  {/if}
</section>
