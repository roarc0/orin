<script lang="ts">
  import { afterNavigate } from '$app/navigation';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import LogOut from '@lucide/svelte/icons/log-out';
  import SwitchAccount from '@lucide/svelte/icons/arrow-right-left';
  import Laptop from '@lucide/svelte/icons/laptop';
  import Check from '@lucide/svelte/icons/check';
  import Copy from '@lucide/svelte/icons/copy';
  import X from '@lucide/svelte/icons/x';
  import UserPlus from '@lucide/svelte/icons/user-plus';
  import type { User } from '$api/user/v1/user_pb.js';
  import Privacy from './Privacy.svelte';
  let privacy:Privacy;
  import GoogleIcon from './GoogleIcon.svelte';
  import ThemeToggle from './ThemeToggle.svelte';

  let { user, mode }: { user: User; mode: string } = $props();
  let open = $state(false);
  let container: HTMLDivElement;
  let trigger: HTMLButtonElement;
  let setup = $state<HTMLDialogElement>();
  let error = $state('');
  let busy = $state(false);
  let copied = $state(false);
  const local = $derived(mode === 'dev');
  const label = $derived(local ? 'Local library' : user.displayName || user.email || 'My account');
  const initials = (name: string) => name.trim().split(/\s+/).slice(0, 2).map(s => s[0]).join('').toUpperCase();
  type Account = { id: string; email: string; name: string; picture: string; active: boolean };
  let accounts = $state<Account[]>([]);
  // Pictures that failed to load fall back to initials instead of a broken image.
  let broken = $state<string[]>([]);
  const others = $derived(accounts.filter(a => !a.active));
  const callback = location.origin + '/auth/callback';

  afterNavigate(() => { open = false; });

  function close() {
    open = false;
    trigger.focus();
  }

  async function copy(value: string) {
    try {
      await navigator.clipboard.writeText(value);
      copied = true;
      setTimeout(() => copied = false, 2000);
    } catch { error = 'Select the text and copy it manually.'; }
  }

  async function loadAccounts() {
    try {
      const res = await fetch('/auth/sessions');
      if (res.ok) accounts = await res.json();
    } catch { /* The menu still works with only the current account. */ }
  }

  export function show() { if (!open) toggle(); trigger.focus(); }

  function toggle() {
    open = !open;
    if (open && mode === 'google') loadAccounts();
  }

  async function switchTo(id: string) {
    busy = true;
    try {
      const res = await fetch('/auth/switch?account=' + encodeURIComponent(id), { method: 'POST' });
      if (!res.ok) throw Error();
      location.replace('/decks');
    } catch {
      busy = false;
      error = 'Could not switch account. Sign in to it again.';
      loadAccounts();
    }
  }

  async function logout(id = '') {
    busy = true;
    try {
      const res = await fetch('/auth/logout' + (id ? '?account=' + encodeURIComponent(id) : ''), { method: 'POST' });
      if (!res.ok && res.status !== 401) throw Error();
      if (id) {
        busy = false;
        accounts = accounts.filter(a => a.id !== id);
      } else location.replace(others.length ? '/decks' : '/login');
    } catch {
      busy = false;
      error = 'Could not sign out. Check your connection and retry.';
    }
  }

  function showSetup() {
    close();
    setup?.showModal();
  }
</script>

{#snippet avatar(picture: string, name: string, size: string)}
  <span class="grid {size} shrink-0 place-items-center overflow-hidden rounded-full bg-primary/10 text-xs font-bold text-primary">
    {#if local}<Laptop size={17} />
    {:else if picture && !broken.includes(picture)}
      <img src={picture} alt="" class="size-full object-cover" referrerpolicy="no-referrer" onerror={() => broken.push(picture)} />
    {:else}{initials(name)}{/if}
  </span>
{/snippet}

<svelte:window onpointerdown={e => { if (!container.contains(e.target as Node)) open = false; }}
  onkeydown={e => { if (open && e.key === 'Escape') close(); }} />

<div class="relative" bind:this={container} onfocusout={e => {
  if (e.relatedTarget && !container.contains(e.relatedTarget as Node)) open = false;
}}>
  <button class="btn btn-ghost gap-2 rounded-full p-1 pr-2" bind:this={trigger}
    aria-label="Account and appearance" aria-expanded={open} aria-controls="account-panel"
    onclick={toggle}>
    {@render avatar(user.picture, label, 'size-8')}
    <span class="hidden max-w-28 truncate text-sm font-medium lg:block">{local ? label : label.split(' ')[0]}</span>
    <ChevronDown size={15} class={open ? 'rotate-180' : ''}/>
  </button>

  <div id="account-panel" hidden={!open} class="surface absolute top-full right-0 z-50 mt-2 max-h-[calc(100dvh-5rem)] w-[min(20rem,calc(100vw-2rem))] overflow-y-auto rounded-2xl p-2 shadow-xl shadow-black/10">
    <div class="flex items-center gap-3 p-3">
      {@render avatar(user.picture, label, 'size-10')}
      <div class="min-w-0">
        <p class="truncate text-sm font-semibold">{label}</p>
        <p class="truncate text-xs text-base-content/65">{local ? 'Development account' : user.email}</p>
      </div>
    </div>
    <a href="/transfer" class="btn btn-ghost w-full justify-start text-sm">Import, export & backup</a>
    <a href="/review" class="btn btn-ghost w-full justify-start text-sm">Study settings & offline review</a>
    <button class="btn btn-ghost w-full justify-start text-sm" onclick={()=>{close();void privacy.open()}}>Privacy and data</button>
    <ThemeToggle {user} {mode} />
    {#if mode === 'google'}
      <button onclick={() => copy(user.id)} class="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-xs text-base-content/70 hover:bg-base-200" aria-label="Copy account ID">
        {#if copied}<Check size={14} /> Copied{:else}<Copy size={14} /> Account ID <span class="truncate font-mono">{user.id}</span>{/if}
      </button>
      {#if others.length}
        <p class="px-3 pt-2 pb-1 text-xs font-semibold text-base-content/60">Switch account</p>
        <ul aria-label="Other signed-in accounts">
          {#each others as account (account.id)}
            <li class="flex items-center gap-1 rounded-lg hover:bg-base-200">
              <button class="flex min-w-0 grow items-center gap-3 px-3 py-2 text-left" disabled={busy} onclick={() => switchTo(account.id)}>
                {@render avatar(account.picture, account.name || account.email, 'size-8')}
                <span class="min-w-0">
                  <span class="block truncate text-sm font-medium">{account.name || account.email}</span>
                  <span class="block truncate text-xs text-base-content/65">{account.email}</span>
                </span>
              </button>
              <button class="btn btn-ghost btn-sm btn-square mr-1" disabled={busy} aria-label="Sign out {account.email}" onclick={() => logout(account.id)}><X size={15}/></button>
            </li>
          {/each}
        </ul>
      {/if}
      <a class="btn btn-ghost w-full justify-start gap-3 font-medium" data-sveltekit-reload href="/auth/login/google">
        {#if others.length}<UserPlus size={16}/> Add another account{:else}<SwitchAccount size={16}/> Add or switch account{/if}
      </a>
      <button class="btn btn-ghost w-full justify-start gap-3 font-medium" disabled={busy} onclick={() => logout()}><LogOut size={16}/> Sign out</button>
    {:else if local}
      <button class="btn btn-ghost w-full justify-start gap-3 font-medium" onclick={showSetup}><GoogleIcon /> Set up Google sign-in</button>
    {/if}
    {#if error}<p role="alert" class="p-2 text-sm text-error">{error}</p>{/if}
  </div>
</div>

<Privacy bind:this={privacy} id={user.id} google={mode==='google'}/>

{#if local}
  <dialog class="modal" bind:this={setup} aria-labelledby="setup-title">
    <div class="modal-box space-y-4 rounded-2xl">
      <div class="flex items-center justify-between gap-3">
        <GoogleIcon /><h2 id="setup-title" class="grow text-base font-semibold">Google sign-in</h2>
        <button class="btn btn-ghost btn-sm btn-square" aria-label="Close setup" onclick={() => setup?.close()}><X size={17}/></button>
      </div>
      <p class="text-sm leading-relaxed">Create a web application in <a class="link text-primary" href="https://console.cloud.google.com/auth/clients" target="_blank" rel="noopener noreferrer">Google Cloud</a> and add this authorized redirect URI.</p>
      <button class="flex w-full items-center justify-between gap-3 rounded-xl bg-base-200 p-3 text-left" onclick={() => copy(callback)} aria-label="Copy redirect URI">
        <code class="text-xs [overflow-wrap:anywhere]">{callback}</code>
        {#if copied}<Check size={16} />{:else}<Copy size={16} />{/if}
      </button>
      <p class="text-sm leading-relaxed">In Orin’s <code>.env</code>, set <code>AUTH_MODE=google</code>, <code>GOOGLE_CLIENT_ID</code> and <code>GOOGLE_CLIENT_SECRET</code>. Restart Orin on this port.</p>
      <p class="text-sm leading-relaxed text-base-content/70">New accounts start empty. Back up your local library before transferring it. See “Google sign-in” in the README.</p>
      {#if error}<p role="alert" class="text-sm text-error">{error}</p>{/if}
    </div>
  </dialog>
{/if}
