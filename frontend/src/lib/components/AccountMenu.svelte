<script lang="ts">
  import { afterNavigate } from '$app/navigation';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import LogOut from '@lucide/svelte/icons/log-out';
  import SwitchAccount from '@lucide/svelte/icons/arrow-right-left';
  import Laptop from '@lucide/svelte/icons/laptop';
  import Check from '@lucide/svelte/icons/check';
  import Copy from '@lucide/svelte/icons/copy';
  import X from '@lucide/svelte/icons/x';
  import type { User } from '$api/user/v1/user_pb.js';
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
  const initials = $derived(label.trim().split(/\s+/).slice(0, 2).map(s => s[0]).join('').toUpperCase());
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

  async function logout() {
    busy = true;
    try {
      const res = await fetch('/auth/logout', { method: 'POST', headers: { 'X-Orin-Account': user.id } });
      if (!res.ok && res.status !== 401) throw Error();
      location.replace('/login');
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

<svelte:window onpointerdown={e => { if (!container.contains(e.target as Node)) open = false; }}
  onkeydown={e => { if (open && e.key === 'Escape') close(); }} />

<div class="relative" bind:this={container} onfocusout={e => {
  if (e.relatedTarget && !container.contains(e.relatedTarget as Node)) open = false;
}}>
  <button class="btn btn-ghost gap-2 rounded-full p-1 pr-2" bind:this={trigger}
    aria-label="Account and appearance" aria-expanded={open} aria-controls="account-panel"
    onclick={() => open = !open}>
    <span class="grid size-8 place-items-center rounded-full bg-primary/10 text-xs font-bold text-primary">
      {#if local}<Laptop size={17} />{:else}{initials}{/if}
    </span>
    <span class="hidden max-w-28 truncate text-sm font-medium lg:block">{local ? label : label.split(' ')[0]}</span>
    <ChevronDown size={15} class={open ? 'rotate-180' : ''}/>
  </button>

  <div id="account-panel" hidden={!open} class="surface absolute top-full right-0 z-50 mt-2 max-h-[calc(100dvh-5rem)] w-[min(20rem,calc(100vw-2rem))] overflow-y-auto rounded-2xl p-2 shadow-xl shadow-black/10">
    <div class="flex items-center gap-3 p-3">
      <span class="grid size-10 shrink-0 place-items-center rounded-full bg-primary/10 text-sm font-bold text-primary">
        {#if local}<Laptop size={20} />{:else}{initials}{/if}
      </span>
      <div class="min-w-0">
        <p class="truncate text-sm font-semibold">{label}</p>
        <p class="truncate text-xs text-base-content/65">{local ? 'Development account' : user.email}</p>
      </div>
    </div>
    <ThemeToggle {user} {mode} />
    {#if mode === 'google'}
      <button onclick={() => copy(user.id)} class="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-xs text-base-content/70 hover:bg-base-200" aria-label="Copy account ID">
        {#if copied}<Check size={14} /> Copied{:else}<Copy size={14} /> Account ID <span class="truncate font-mono">{user.id}</span>{/if}
      </button>
      <a class="btn btn-ghost w-full justify-start gap-3 font-medium" data-sveltekit-reload href="/auth/login/google">
        <SwitchAccount size={16}/> Switch account
      </a>
      <button class="btn btn-ghost w-full justify-start gap-3 font-medium" disabled={busy} onclick={logout}><LogOut size={16}/> Sign out</button>
    {:else if local}
      <button class="btn btn-ghost w-full justify-start gap-3 font-medium" onclick={showSetup}><GoogleIcon /> Set up Google sign-in</button>
    {/if}
    {#if error}<p role="alert" class="p-2 text-sm text-error">{error}</p>{/if}
  </div>
</div>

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
