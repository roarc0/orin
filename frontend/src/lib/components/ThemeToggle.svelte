<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { userClient } from '#lib/api/client.ts';
  import type { User } from '$api/user/v1/user_pb.js';
  import Check from '@lucide/svelte/icons/check';
  import Monitor from '@lucide/svelte/icons/monitor';
  import Sun from '@lucide/svelte/icons/sun';
  import Moon from '@lucide/svelte/icons/moon';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';

  let { user, mode }: { user: User; mode: string } = $props();
  const standard = [
    { name:'system', label:'System', icon:Monitor },
    { name:'light', label:'Light', icon:Sun },
    { name:'dark', label:'Dark', icon:Moon },
  ];
  const themes = ['mint','rose','amber','nord','dim','midnight','coffee','corporate'];
  const accents = [
    ['Slate','#475569','#64748b'], ['Blue','#2563eb','#0891b2'],
    ['Teal','#0f766e','#0369a1'], ['Green','#15803d','#0d9488'],
    ['Orange','#c2410c','#a16207'], ['Red','#dc2626','#9333ea'],
    ['Pink','#be185d','#7c3aed'], ['Violet','#7c3aed','#db2777'],
  ];
  const valid = (name:string) => themes.includes(name) || standard.some(t => t.name === name);
  type Preference = { theme:string; primaryColor:string; secondaryColor:string };
  let saved = $state.raw<Preference>(untrack(() => ({
    theme:valid(user.theme) ? user.theme : 'system', primaryColor:user.primaryColor, secondaryColor:user.secondaryColor,
  })));
  let custom = $state(false);
  let dark = $state(false);
  let saving = $state(false);
  let failed = $state(false);
  const key = $derived('orin-theme-' + user.id);
  const selected = $derived(accents.find(([,p,s]) => saved.primaryColor === p && saved.secondaryColor === s)?.[0]);

  function palette(theme:string) {
    if (theme === 'system') return dark ? 'orindark' : 'orinlight';
    return ['light','dark','mint'].includes(theme) ? 'orin' + theme : theme;
  }

  function color(role:string, hex:string) {
    const root = document.documentElement.style;
    const token = '--color-' + role;
    if (!hex) {
      root.removeProperty(token);
      root.removeProperty(token + '-content');
      return;
    }
    const [r,g,b] = [1,3,5].map(i => {
      const c = parseInt(hex.slice(i,i+2),16) / 255;
      return c <= .04045 ? c/12.92 : ((c+.055)/1.055)**2.4;
    });
    const luminance = .2126*r + .7152*g + .0722*b;
    root.setProperty(token,hex);
    root.setProperty(token + '-content', luminance > .179 ? '#000' : '#fff');
  }

  $effect(() => {
    document.documentElement.dataset.theme = palette(saved.theme);
    document.documentElement.toggleAttribute('data-custom-primary', !!saved.primaryColor);
    color('primary',saved.primaryColor);
    color('secondary',saved.secondaryColor);
  });

  async function save(change: Partial<Preference>) {
    if (saving) return;
    const previous = saved;
    saved = {...saved,...change};
    saving = true;
    failed = false;
    try {
      await userClient.setTheme(saved);
      try {
        localStorage.setItem(key, JSON.stringify(saved));
        if (mode === 'dev') localStorage.removeItem('orin-theme');
      } catch { /* The account still has the saved preference. */ }
    } catch {
      saved = previous;
      failed = true;
    } finally { saving = false; }
  }

  onMount(() => {
    const query = matchMedia('(prefers-color-scheme: dark)');
    const update = () => { dark = query.matches; };
    update();
    const sync = (e: StorageEvent) => {
      if (e.key !== key || !e.newValue) return;
      try {
        const value = JSON.parse(e.newValue);
        if (valid(value.theme) && [value.primaryColor,value.secondaryColor].every(hex => /^(#[0-9a-f]{6})?$/i.test(hex))) saved = value;
      } catch { /* Ignore older browser preferences. */ }
    };
    if (mode === 'dev' && !user.theme) {
      try {
        const old = localStorage.getItem('orin-theme');
        if (old && valid(old)) void save({theme:old});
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

<fieldset class="my-1 min-w-0 space-y-3 border-y border-base-300 px-2 py-3" disabled={saving}>
  <div class="flex items-center justify-between gap-2">
    <p class="text-sm font-semibold">Appearance</p>
    <select class="select select-xs w-auto max-w-36 rounded-lg bg-base-200 text-xs shadow-none" aria-label="Theme"
      value={saved.theme} onchange={e => save({theme:e.currentTarget.value})}>
      {#each standard as t}<option value={t.name}>{t.label}</option>{/each}
      <optgroup label="More themes">
        {#each themes as name}<option value={name}>{name[0].toUpperCase()+name.slice(1)}</option>{/each}
      </optgroup>
    </select>
  </div>
  <div class="grid grid-cols-3 gap-1 rounded-xl bg-base-200 p-1" role="group" aria-label="Color mode">
    {#each standard as t}
      <button class="flex min-h-8 items-center justify-center gap-1.5 rounded-lg text-xs font-medium hover:bg-base-100/60 aria-pressed:bg-base-100 aria-pressed:shadow-sm"
        aria-pressed={saved.theme === t.name} onclick={() => save({theme:t.name})}>
        <t.icon size={14}/>{t.label}
      </button>
    {/each}
  </div>
  <div>
    <div class="flex items-center justify-between text-xs text-base-content/70">
      <span role="status">{saving ? 'Saving…' : selected || (saved.primaryColor || saved.secondaryColor ? 'Custom colors' : 'Theme colors')}</span>
      <button class="px-1 py-1 hover:underline disabled:opacity-40" disabled={!saved.primaryColor && !saved.secondaryColor}
        onclick={() => save({primaryColor:'',secondaryColor:''})}>Reset colors</button>
    </div>
    <div class="grid grid-cols-8" role="group" aria-label="Accent colors">
      {#each accents as [name,primaryColor,secondaryColor]}
        <button class="grid h-9 place-items-center rounded-lg hover:bg-base-200" aria-label={name} title={name} aria-pressed={name === selected}
          onclick={() => save({primaryColor,secondaryColor})}>
          <span class="grid size-6 place-items-center rounded-full border border-white/25 text-white" style:background-color={primaryColor}>
            {#if name === selected}<Check size={15} strokeWidth={3} />{/if}
          </span>
        </button>
      {/each}
    </div>
    <button class="mt-1 flex min-h-8 w-full items-center gap-2 rounded-lg px-1 text-xs font-medium hover:bg-base-200"
      aria-expanded={custom} onclick={() => custom = !custom}>
      <span class="flex -space-x-1"><span class="size-3 rounded-full bg-primary"></span><span class="size-3 rounded-full bg-secondary"></span></span>
      Custom colors <ChevronDown size={14} class={custom ? 'ml-auto rotate-180' : 'ml-auto'} />
    </button>
    {#if custom}
      <div class="mt-1 grid grid-cols-2 gap-2">
        {#each ['primaryColor','secondaryColor'] as field}
          <label class="flex min-w-0 cursor-pointer items-center gap-2 rounded-lg border border-base-300 p-2 text-xs">
            <input type="color" class="size-6 shrink-0 cursor-pointer bg-transparent"
              value={field === 'primaryColor' ? saved.primaryColor || '#2563eb' : saved.secondaryColor || '#0d9488'}
              onchange={e => save({[field]:e.currentTarget.value})}/>
            {field === 'primaryColor' ? 'Primary' : 'Secondary'}
          </label>
        {/each}
      </div>
    {/if}
  </div>
  {#if failed}<p role="alert" class="text-xs text-error">Colors couldn’t be saved. Try again.</p>{/if}
</fieldset>
