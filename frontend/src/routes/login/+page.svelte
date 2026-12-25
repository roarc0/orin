<script lang="ts">
  import { page } from '$app/state';
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import Landscape from '#lib/components/Landscape.svelte';
  import GoogleIcon from '#lib/components/GoogleIcon.svelte';

  const issue = $derived(page.url.searchParams.get('error'));
</script>

<svelte:head><title>Sign in | Orin</title></svelte:head>

<main class="grid min-h-dvh place-items-center bg-base-200 p-4">
  <section class="surface w-full max-w-[26rem] overflow-hidden rounded-3xl shadow-lg shadow-base-content/5">
    <div class="relative h-36 overflow-hidden bg-gradient-to-br from-primary/5 to-secondary/10 text-primary">
      <div class="absolute inset-0 isolate"><Landscape /></div>
      <div class="absolute top-6 left-7 flex items-center gap-2 text-xl font-bold tracking-tight text-base-content">
        <span class="grid size-9 place-items-center rounded-xl bg-primary text-primary-content"><Lightbulb size={21}/></span> Orin
      </div>
    </div>
    <div class="space-y-6 p-6 sm:p-8">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">Sign in to Orin</h1>
        <p class="mt-2 text-sm leading-relaxed text-base-content/70">Pick up where you left off with your decks, study progress and drafts.</p>
      </div>
      {#if issue}
        <p class="rounded-xl bg-base-200 p-3 text-sm" role="alert">
          {issue === 'cancelled' ? 'Sign-in was cancelled.' : issue === 'expired' ? 'Your session expired. Please sign in again.' : 'Google sign-in didn’t finish. Please try again.'}
        </p>
      {/if}
      <a href="/auth/login/google" data-sveltekit-reload class="btn h-12 w-full gap-3 border-base-300 bg-base-100 shadow-none hover:bg-base-200">
        <GoogleIcon /> Sign in with Google
      </a>
      {#if page.data.user}
        <a class="block text-center text-sm font-medium text-primary" data-sveltekit-reload href="/decks">Return to your library</a>
      {/if}
    </div>
  </section>
</main>

<style>
  section :global(svg[viewBox="0 0 640 220"]) {
    width: 100%;
    height: 100%;
    mask-image: linear-gradient(90deg, transparent, black 64%);
  }
</style>
