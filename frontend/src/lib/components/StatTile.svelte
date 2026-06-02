<script lang="ts">
  import BookOpen from '@lucide/svelte/icons/book-open';
import Clock3 from '@lucide/svelte/icons/clock-3';
import Layers3 from '@lucide/svelte/icons/layers-3';

  type StatIcon = 'book' | 'clock' | 'layers';

  let {
    label,
    value,
    icon,
    tone = 'primary',
  }: {
    label: string;
    value: string | number;
    icon?: StatIcon;
    tone?: 'primary' | 'secondary' | 'accent' | 'neutral';
  } = $props();

  const toneClasses = {
    primary: 'bg-primary/10 text-primary',
    secondary: 'bg-secondary/10 text-secondary',
    accent: 'bg-accent/10 text-accent',
    neutral: 'bg-neutral/10 text-neutral',
  };
</script>

<div class="metric-card">
  <div class="flex items-start justify-between gap-3">
    <div>
      <p class="text-sm text-base-content/60">{label}</p>
      <p class="mt-1 text-3xl font-semibold tabular-nums">{value}</p>
    </div>
    {#if icon}
      <div class="rounded-box p-2 {toneClasses[tone]}">
        {#if icon === 'book'}
          <BookOpen size={20} />
        {:else if icon === 'clock'}
          <Clock3 size={20} />
        {:else if icon === 'layers'}
          <Layers3 size={20} />
        {/if}
      </div>
    {/if}
  </div>
</div>
