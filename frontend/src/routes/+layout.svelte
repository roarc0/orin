<script lang="ts">
  import '../app.css';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
import Dumbbell from '@lucide/svelte/icons/dumbbell';
import Layers3 from '@lucide/svelte/icons/layers-3';
import Repeat2 from '@lucide/svelte/icons/repeat-2';
  import ThemeToggle from '$lib/components/ThemeToggle.svelte';

  let { children } = $props();
</script>

<div class="min-h-screen bg-base-200 text-base-content">
  <header class="sticky top-0 z-30 border-b border-base-300 bg-base-100/90 backdrop-blur">
    <div class="mx-auto flex h-16 max-w-7xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
      <a class="flex min-w-0 items-center gap-3" href="/decks" aria-label="Orin decks">
        <span class="grid size-10 shrink-0 place-items-center rounded-box bg-primary text-primary-content">
          <Lightbulb size={22} />
        </span>
        <span class="min-w-0">
          <span class="block truncate text-lg font-semibold leading-5">Orin</span>
          <span class="block truncate text-xs text-base-content/55">Focused spaced repetition</span>
        </span>
      </a>

      <nav class="hidden items-center gap-1 md:flex" aria-label="Primary">
        <a class="btn btn-ghost btn-sm" href="/decks">
          <Layers3 size={16} />
          Decks
        </a>
        <a class="btn btn-ghost btn-sm" href="/review">
          <Dumbbell size={16} />
          Review
        </a>
        <a class="btn btn-ghost btn-sm" href="/transfer">
          <Repeat2 size={16} />
          Import/Export
        </a>
      </nav>

      <div class="flex items-center gap-2">
        <ThemeToggle />
      </div>
    </div>
  </header>

  <main class="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
    {@render children()}
  </main>

  <nav class="border-t border-base-300 bg-base-100 px-4 py-3 md:hidden" aria-label="Mobile primary">
    <div class="mx-auto grid max-w-md grid-cols-3 gap-2">
      <a class="btn btn-ghost btn-sm" href="/decks">
        <Layers3 size={18} />
        Decks
      </a>
      <a class="btn btn-ghost btn-sm" href="/review">
        <Dumbbell size={18} />
        Review
      </a>
      <a class="btn btn-ghost btn-sm" href="/transfer">
        <Repeat2 size={18} />
        Transfer
      </a>
    </div>
  </nav>
</div>
