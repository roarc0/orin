<script lang="ts">
  import { onMount } from 'svelte';
  import { fly } from 'svelte/transition';
  import Flame from '@lucide/svelte/icons/flame';
  import { reviewClient } from '#lib/api/client.ts';
  import { firstFinishToday, summarize } from '#lib/studyStats.ts';

  let { owner }: { owner: string } = $props();
  let days = $state(0);
  let gained = $state(false);

  onMount(() => {
    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout>;
    async function load() {
      try {
        const stats = await reviewClient.stats({ timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC' }, { signal: controller.signal });
        const { streak, today } = summarize(stats.days);
        // Practice alone does not extend the streak.
        if (controller.signal.aborted || !today) return;
        if (!firstFinishToday(owner, stats.today) || matchMedia('(prefers-reduced-motion: reduce)').matches) {
          days = streak;
          return;
        }
        days = streak - 1;
        gained = true;
        timer = setTimeout(() => days = streak, 900);
      } catch { /* The summary is complete without the streak. */ }
    }
    void load();
    return () => { controller.abort(); clearTimeout(timer); };
  });
</script>

{#if days || gained}
  <p class="mt-5 flex items-center justify-center gap-2 font-semibold" role="status">
    <Flame size={26} class="text-orange-500"/>
    <span class="grid overflow-hidden text-3xl tabular-nums">
      {#key days}
        <span class="col-start-1 row-start-1" in:fly={{ y: gained ? 28 : 0, duration: 450 }} out:fly={{ y: -28, duration: 450 }}>{days}</span>
      {/key}
    </span>
    day streak
  </p>
{/if}
