<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import Check from '@lucide/svelte/icons/check';
  import { userClient } from '#lib/api/client.ts';
  import type { User } from '$api/user/v1/user_pb.js';

  let { user, mode }: { user: User; mode: string } = $props();
  const themes = {
    system: 'System', light: 'Light', dark: 'Dark', mint: 'Mint', rose: 'Rose', amber: 'Amber',
    nord: 'Nord', dim: 'Dim', midnight: 'Midnight', coffee: 'Coffee', corporate: 'Corporate',
  };
  type Theme = keyof typeof themes;
  const valid = (value: string): value is Theme => Object.hasOwn(themes, value);
  let choice = $state<Theme>(untrack(() => valid(user.theme) ? user.theme : 'system'));
  const standard: Theme[] = ['system','light','dark'];
  const colors = (Object.keys(themes) as Theme[]).filter(theme => !standard.includes(theme));
  let expanded = $state(false);
  let dark = $state(false);
  let saving = $state(false);
  let failed = $state(false);
  const key = $derived('orin-theme-' + user.id);

  function palette(name: string) {
    if (name === 'system') return dark ? 'orindark' : 'orinlight';
    return ['light','dark','mint'].includes(name) ? 'orin' + name : name;
  }

  $effect(() => { document.documentElement.dataset.theme = palette(choice); });

  async function select(next: Theme) {
    const previous = choice;
    choice = next;
    saving = true;
    failed = false;
    try {
      await userClient.setTheme({ theme: next });
      try {
        localStorage.setItem(key, next);
        if (mode === 'dev') localStorage.removeItem('orin-theme');
      } catch { /* The account still has the saved preference. */ }
    } catch {
      choice = previous;
      failed = true;
    } finally { saving = false; }
  }

  onMount(() => {
    const query = matchMedia('(prefers-color-scheme: dark)');
    const update = () => { dark = query.matches; };
    update();
    const sync = (e: StorageEvent) => {
      if (e.key === key && e.newValue && valid(e.newValue)) choice = e.newValue;
    };
    if (mode === 'dev' && !user.theme) {
      try {
        const old = localStorage.getItem('orin-theme');
        if (old && valid(old)) void select(old);
      } catch { /* Storage may be disabled. */ }
    }
    query.addEventListener('change', update);
    window.addEventListener('storage', sync);
    return () => {
      query.removeEventListener('change', update);
      window.removeEventListener('storage', sync);
    };
  });
</script>

<div class="my-1 border-y border-base-300 px-2 py-3">
  <div class="mb-3 flex items-center justify-between px-1 text-sm">
    <p class="font-medium">Appearance</p>
    <span class="text-xs text-base-content/65" role="status">{saving ? 'Saving…' : themes[choice]}</span>
  </div>
  <div class="grid grid-cols-3 gap-1.5" role="group" aria-label="Theme">
    {#each standard as theme}
      <button class="group grid justify-items-center gap-1 rounded-lg border border-transparent py-1 text-xs hover:bg-base-200 aria-pressed:border-primary/40 aria-pressed:bg-primary/5"
        aria-pressed={choice === theme} disabled={saving} onclick={() => select(theme)}>
        <span data-theme={palette(theme)} class="flex h-6 w-12 items-center justify-center gap-1 rounded-md border border-base-300 bg-base-100">
          <span class="grid size-3.5 place-items-center rounded-full bg-primary text-primary-content">
            {#if choice === theme}<Check size={11} strokeWidth={3} />{/if}
          </span>
          <span class="size-2.5 rounded-full bg-secondary"></span>
        </span>
        {themes[theme]}
      </button>
    {/each}
  </div>
  <button class="mt-1 flex min-h-9 w-full items-center gap-2 rounded-lg px-2 text-sm hover:bg-base-200"
    aria-expanded={expanded} onclick={() => expanded = !expanded}>
    <span class="flex -space-x-1" aria-hidden="true">
      {#each ['orinmint', 'rose', 'amber'] as name}
        <span data-theme={name} class="size-3 rounded-full border border-base-100 bg-primary"></span>
      {/each}
    </span>
    More themes <ChevronDown size={15} class={expanded ? 'ml-auto rotate-180' : 'ml-auto'} />
  </button>
  {#if expanded}
    <div class="mt-1 grid grid-cols-2 gap-1" role="group" aria-label="Color themes">
      {#each colors as theme}
        <button class="flex min-h-10 items-center gap-2 rounded-lg border border-transparent px-2 text-xs hover:bg-base-200 aria-pressed:border-primary/40 aria-pressed:bg-primary/5"
          aria-pressed={choice === theme} disabled={saving} onclick={() => select(theme)}>
          <span data-theme={palette(theme)} class="grid size-5 place-items-center rounded-full border border-base-300 bg-base-100">
            <span class="size-2.5 rounded-full bg-primary"></span>
          </span>
          {themes[theme]} {#if choice === theme}<Check size={14} class="ml-auto"/>{/if}
        </button>
      {/each}
    </div>
  {/if}
  {#if failed}<p role="alert" class="mt-2 text-xs text-error">Theme couldn’t be saved. Try again.</p>{/if}
</div>
