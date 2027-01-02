<script lang="ts">
  import { onMount } from 'svelte';
  import CheckCircle from '@lucide/svelte/icons/circle-check';
  import Volume from '@lucide/svelte/icons/volume-2';
  import Muted from '@lucide/svelte/icons/volume-x';
  import { chime, chimeMuted, muteChime } from '#lib/chime.ts';

  let muted = $state(chimeMuted());
  const colors = ['bg-primary', 'bg-success', 'bg-warning', 'bg-accent'];
  // Aim pieces around a circle, alternating near and far so the burst looks uneven.
  const pieces = Array.from({ length: 18 }, (_, i) => {
    const angle = i / 18 * 2 * Math.PI;
    const reach = i % 2 ? 6 : 9;
    return { color: colors[i % colors.length], x: Math.cos(angle) * reach, y: Math.sin(angle) * reach * 0.7, turn: 180 + i * 40 };
  });

  onMount(() => { if (!muted) chime(); });

  function toggle() {
    muted = !muted;
    muteChime(muted);
    if (!muted) chime();
  }
</script>

<div class="relative mx-auto mb-5 w-fit">
  <div aria-hidden="true">
    {#each pieces as p}
      <span class="piece absolute top-1/2 left-1/2 h-2.5 w-1.5 rounded-sm opacity-0 {p.color}" style="--x:{p.x}rem;--y:{p.y}rem;--turn:{p.turn}deg"></span>
    {/each}
  </div>
  <CheckCircle class="check text-success" size={56}/>
</div>
<button class="btn btn-ghost btn-sm btn-square absolute top-3 right-3" aria-label="End-of-session sound" aria-pressed={!muted}
  title={muted ? 'Turn sound on' : 'Turn sound off'} onclick={toggle}>
  {#if muted}<Muted size={16}/>{:else}<Volume size={16}/>{/if}
</button>

<style>
  @media (prefers-reduced-motion: no-preference) {
    .piece { animation: burst 1.1s cubic-bezier(.15,.7,.4,1) .15s; }
    div :global(.check) { animation: pop .45s cubic-bezier(.3,1.6,.6,1); }
  }
  @keyframes burst {
    from { opacity: 1; transform: translate(-50%,-50%); }
    60% { opacity: 1; }
    to { opacity: 0; transform: translate(calc(-50% + var(--x)),calc(-50% + var(--y) + 2rem)) rotate(var(--turn)); }
  }
  @keyframes pop { from { transform: scale(.4); } }
</style>
