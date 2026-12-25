<script lang="ts">
  import { onMount } from 'svelte';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { dev } from '$app/env';
  import { reviewClient, userClient } from '#lib/api/client.ts';
  import { discard, snapshot, store, unlock, type Pack, type Vault } from '#lib/offline.ts';
  import { ReviewCardFilter, type Rating } from '$api/review/v1/review_pb.js';
  import { clozeIds } from '#lib/cloze.ts';
  import { swipe } from '#lib/swipe.ts';
  import StudyPrompt from '#lib/components/StudyPrompt.svelte';
  import RatingBar from '#lib/components/RatingBar.svelte';

  let revision = $state<string|null>(null);
  let pack = $state.raw<Pack>();
  let vault:Vault;
  let password = $state('');
  let busy = $state(false);
  let error = $state('');
  let ready = $state(false);
  let revealed = $state(false);
  let rate = $state(1);
  const card = $derived(pack?.cards[pack.pending.length]);
  const front = $derived(card && ((card.cardType==='cloze' && card.fields.text) || card.fields.front || card.fields.field_1 || card.fields.text || ''));
  const ids = $derived(clozeIds(front || ''));
  const index = $derived(Number(card?.template.split('_')[1] ?? 1));

  onMount(() => {
    try { revision = snapshot(); }
    catch { error = 'Device storage is unavailable.'; return; }
    if (dev || !navigator.serviceWorker) return;
    void navigator.serviceWorker.ready.then(() => ready = true);
  });

  async function save(next:Pack) {
    await store(vault,next);
    revision = vault.revision;
    pack = next;
  }

  async function open() {
    if (busy) return;
    busy = true;
    error = '';
    try {
      const result = await unlock(password,revision);
      vault = result.vault;
      if (result.pack) pack = result.pack;
      else {
        const {user} = await userClient.getCurrentUser({});
        if (!user) throw Error();
        const {cards} = await reviewClient.getCards({filter:ReviewCardFilter.DUE,limit:20},{headers:{'X-Orin-Account':user.id}});
        const due = cards.filter(c => c.dueAt);
        if (!due.length) { error='No cards due right now.'; return; }
        // Leave storage headroom for ratings on image-heavy downloads.
        while (due.length) {
          try {
            await save({owner:user.id,cards:due,pending:[],synced:0,skipped:0});
            break;
          } catch (e) {
            if (!(e instanceof DOMException) || e.name!=='QuotaExceededError' || due.length===1) throw e;
            due.splice(Math.floor(due.length/2));
          }
        }
      }
      password = '';
    } catch { error = revision ? 'Could not unlock. Check your passphrase or reload.' : 'Download failed. Check sign-in, connection and free storage.'; }
    finally { busy = false; }
    await sync();
  }

  async function grade(rating:Rating) {
    if (!pack || !card || !revealed || busy) return;
    busy = true;
    try {
      await save({...pack,pending:[...pack.pending,rating]});
      revealed = false;
      window.scrollTo(0,0);
    } catch { error='Could not save your rating. Check storage and reload before continuing.'; return; }
    finally { busy = false; }
    await sync();
  }

  async function sync() {
    if (busy || !pack?.pending.length || !navigator.onLine) return;
    busy = true;
    error = '';
    try {
      const {user} = await userClient.getCurrentUser({},{timeoutMs:5000});
      if (user?.id !== pack.owner) { error='Sign in to the original account to sync.'; return; }
      while (pack.pending.length) {
        const current = pack.cards[0];
        const res = await reviewClient.submitReview({
          cardId:current.id, expectedDueAt:current.dueAt, rating:pack.pending[0]
        },{headers:{'X-Orin-Account':pack.owner}, timeoutMs:8000}).catch(e => {
          if (e instanceof ConnectError && e.code===Code.NotFound) return {reviewId:0n};
          throw e;
        });
        await save({...pack,cards:pack.cards.slice(1),pending:pack.pending.slice(1),
          synced:pack.synced+Number(!!res.reviewId),skipped:pack.skipped+Number(!res.reviewId)});
      }
    } catch { error='Sync paused. Your ratings are saved here. Check your account and retry.'; }
    finally { busy=false; }
  }

  function remove() {
    if (!confirm('Delete this download and any unsynced ratings from this device?')) return;
    try { discard(revision); location.reload(); }
    catch { error='Download changed in another tab. Reload before deleting.'; }
  }
</script>

<svelte:window ononline={sync} onkeydown={e => {
  if (!card || busy || e.target instanceof HTMLButtonElement || e.repeat || e.altKey || e.ctrlKey || e.metaKey) return;
  if (e.code==='Space') {e.preventDefault(); revealed=true;}
  else if (/^[1-4]$/.test(e.key)) void grade(Number(e.key));
}}/>
<svelte:head><title>Offline review | Orin</title></svelte:head>
<main class="mx-auto max-w-2xl space-y-5 px-4 py-6">
  <header class="flex items-center justify-between">
    <h1 class="text-xl font-semibold">Offline review</h1>
    <a href="/review" data-sveltekit-reload class="btn btn-ghost btn-sm">Exit</a>
  </header>
  {#if error}<p class="text-sm text-error" role="alert">{error}</p>{/if}
  {#if pack}
    <div class="flex flex-wrap items-center justify-between gap-2 text-sm" role="status">
      <span>{pack.cards.length-pack.pending.length} left · {pack.pending.length} pending · {pack.synced} synced</span>
      {#if pack.pending.length}<button class="btn btn-soft btn-sm" disabled={busy} onclick={sync}>Sync now</button>{/if}
    </div>
    {#if pack.skipped}<p class="text-sm">{pack.skipped} already rated, rescheduled or unavailable. No duplicate ratings applied.</p>{/if}
    {#if card}
      <section {@attach swipe(revealed,grade,()=>revealed=true)} class="surface grid min-h-[45dvh] content-center rounded-3xl p-6 text-center [overflow-wrap:anywhere]">
        {#key card.id}
          <StudyPrompt fields={card.fields} template={card.template} front={front ?? ''} back={card.fields.back || card.fields.field_2 || ''} active={ids.includes(index)?index:ids[0]} mode="standard" bind:revealed deckId={card.deckId} bind:rate/>
        {/key}
      </section>
      <div class="sticky bottom-0 bg-base-200 py-4">
        <RatingBar {card} bind:revealed saving={busy} advance={grade}/>
      </div>
    {:else}
      <p class="surface rounded-2xl p-6 text-center">{pack.pending.length ? 'Round complete. Reconnect here to sync your ratings.' : 'All ratings processed. Remove this download to start another round.'}</p>
    {/if}
  {:else}
    <form class="surface space-y-4 rounded-2xl p-5" onsubmit={e => {e.preventDefault(); void open()}}>
      <h2 class="font-semibold">{revision?'Unlock downloaded cards':'Take up to 20 due cards with you'}</h2>
      <p class="text-sm leading-relaxed">One encrypted download per browser. Keep your passphrase safe. Return here and unlock to sync with the original account. Clearing site data removes pending ratings.</p>
      <input type="password" required minlength="8" autocomplete={revision?'current-password':'new-password'} class="input w-full" aria-label="Offline passphrase" placeholder="Offline passphrase · 8+ characters" bind:value={password}/>
      {#if !ready && !revision}<p class="text-sm">{dev?'Offline downloads require a production build.':!navigator.serviceWorker?'Use HTTPS or localhost in a supported browser.':'Preparing offline access…'}</p>{/if}
      <button class="btn btn-primary w-full" disabled={busy || (!ready && !revision)}>{revision?'Unlock':'Save on this device'}</button>
    </form>
  {/if}
  {#if revision}<button class="btn btn-ghost btn-sm" disabled={busy} onclick={remove}>Remove download</button>{/if}
</main>
