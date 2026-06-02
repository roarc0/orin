<script lang="ts">
  import Palette from '@lucide/svelte/icons/palette';
  import { onMount } from 'svelte';

  const storageKey = 'orin-theme';
  const themes = {
    system: { label: 'System', light: 'orinlight', dark: 'orindark' },
    light: { label: 'Light', light: 'orinlight', dark: 'orinlight' },
    dark: { label: 'Dark', light: 'orindark', dark: 'orindark' },
    dim: { label: 'Dim (Soft Gray)', light: 'dim', dark: 'dim' },
    mint: { label: 'Mint', light: 'orinmint', dark: 'orinmint' },
    corporate: { label: 'Corporate', light: 'corporate', dark: 'corporate' },
    nord: { label: 'Nord', light: 'nord', dark: 'nord' },
    midnight: { label: 'Midnight', light: 'midnight', dark: 'midnight' },
    coffee: { label: 'Coffee', light: 'coffee', dark: 'coffee' },
    rose: { label: 'Rose', light: 'rose', dark: 'rose' },
    amber: { label: 'Amber', light: 'amber', dark: 'amber' },
  };

  type ThemeChoice = keyof typeof themes;

  let choice = $state<ThemeChoice>('system');
  let systemDark = $state(false);

  function resolvedTheme() {
    const theme = themes[choice] ?? themes.system;
    return systemDark ? theme.dark : theme.light;
  }

  function applyTheme() {
    document.documentElement.dataset.theme = resolvedTheme();
  }

  function setChoice(next: string) {
    const normalized = (next in themes ? next : 'system') as ThemeChoice;
    choice = normalized;
    localStorage.setItem(storageKey, normalized);
    applyTheme();
  }

  onMount(() => {
    const query = window.matchMedia('(prefers-color-scheme: dark)');
    systemDark = query.matches;
    const stored = localStorage.getItem(storageKey);
    choice = stored && stored in themes ? (stored as ThemeChoice) : 'system';
    applyTheme();

    const update = (event: MediaQueryListEvent) => {
      systemDark = event.matches;
      applyTheme();
    };

    query.addEventListener('change', update);
    return () => query.removeEventListener('change', update);
  });
</script>

<div class="flex items-center gap-2" aria-label="Theme">
  <Palette class="hidden text-base-content/60 sm:block" size={17} />
  <select
    class="select select-bordered select-sm w-32"
    aria-label="Theme"
    bind:value={choice}
    onchange={(event) => setChoice(event.currentTarget.value)}
  >
    {#each Object.entries(themes) as [value, theme]}
      <option {value}>{theme.label}</option>
    {/each}
  </select>
</div>
