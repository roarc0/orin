<script lang="ts">
  import { onMount } from 'svelte';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { timestampDate } from '@bufbuild/protobuf/wkt';
  import Undo from '@lucide/svelte/icons/undo';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import CheckCircle2 from '@lucide/svelte/icons/circle-check';
  import Flag from '@lucide/svelte/icons/flag';
  import CardTutor from './CardTutor.svelte';
  import FlaggedNotes from './FlaggedNotes.svelte';
  import type { Note } from '$api/note/v1/note_pb.js';
  import Eye from '@lucide/svelte/icons/eye';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { Rating, ReviewCardFilter, type ReviewCard } from '$api/review/v1/review_pb.js';
  import { deckClient, noteClient, reviewClient } from '#lib/api/client.ts';
  import { clozeIds } from '#lib/cloze.ts';
  import StudyPrompt from './StudyPrompt.svelte';
  import { page } from '$app/state';
  import { bookmark, type Bookmark } from '#lib/library.ts';
  const owner=$derived(page.data.user!.id);
  let mode=$state('standard');
  let rate=$state(1);
  let offset=$state('');
  let saved:Bookmark|undefined;

  let { deck, decks, practice, quick, custom }: {
    custom: { minutes:number; count:number; focus:string; topic:string } | null;
    deck?: Deck;
    decks: Deck[];
    practice: boolean;
    quick: boolean;
  } = $props();
  const next = $derived(deck && decks.find(d => d.id !== deck.id && d.dueCount));
  const names = $derived(new Map(decks.map(d => [d.id, d.name])));
  const due = $derived(deck?.dueCount ?? decks.reduce((sum, d) => sum + d.dueCount, 0));
  const grades = [
    { label: 'Again', value: Rating.AGAIN, style: 'btn-error' },
    { label: 'Hard', value: Rating.HARD, style: 'btn-warning' },
    { label: 'Good', value: Rating.GOOD, style: 'btn-success' },
    { label: 'Easy', value: Rating.EASY, style: 'btn-info' },
  ];

  let cards = $state.raw<ReviewCard[]>([]);
  let missed = $state.raw<ReviewCard[]>([]);
  let retrying = $state(false);
  let pageToken = $state('');
  let completed = $state(0);
  let initialDone=$state(0);
  let remaining = $state(0);
  let last = $state.raw<{ card: ReviewCard; rating: Rating; id: bigint; next: string } | null>(null);
  let undoError = $state('');
  let undoing = $state(false);
  let ratings = $state<number[]>([]);
  let revealed = $state(false);
  let loading = $state(true);
  let flagging = $state(false);
  let flagError = $state('');
  let saving = $state(false);
  let error = $state('');
  const practiceRound = $derived(practice || retrying);
  const card = $derived(cards[0]);
  let elapsed = $state(0);
  const duration = $derived((custom?.minutes ?? 0)*60);
  const left = $derived(Math.max(0,duration-elapsed));
  const recall = $derived(ratings.reduce((sum,n) => sum+(n||0),0));
  const total = $derived(quick || retrying || custom
    ? completed + cards.length
    : Math.max(completed + cards.length, practice && deck ? deck.cardCount - deck.suspendedCount : due+initialDone));
  const checkingRemaining = $derived(quick && completed === 10 && !retrying);

  async function loadCards() {
    loading = true;
    error = '';
    try {
      if (checkingRemaining) {
        const latest = await deckClient.listDecks({});
        remaining = latest.decks.reduce((sum, d) => sum + d.dueCount, 0);
        return;
      }
      // Grading removes rows from the due queue, so only practice advances the offset.
      offset=practice?pageToken:'';
      const res = await reviewClient.getCards({
        deckId: deck?.id ?? '',
        limit: quick ? 10 - completed : custom?.count ? custom.count-completed : 50,
        focus: custom?.focus,
        topic: custom?.topic,
        pageToken: offset,
        filter: practice ? ReviewCardFilter.ALL : ReviewCardFilter.DUE,
      });
      cards = res.cards;
      pageToken = res.nextPageToken;
      if(saved){
        const ids=saved.ids;
        const byId=new Map(cards.map(c=>[c.id,c]));
        const current=ids.flatMap(id=>byId.get(id)??[]);
        cards=practice ? current : [...current,...cards.filter(c=>!ids.includes(c.id))];
        revealed=saved.revealed && cards[0]?.id===ids[0];
        saved=undefined;
      }
    } catch {
      error = checkingRemaining
        ? 'Reviews saved. Retry to check how many cards remain.'
        : 'Could not load your cards. Check your connection and retry.';
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    const resume=!custom && page.url.searchParams.has('resume') && bookmark(owner);
    if(resume && resume.deck===(deck?.id??'') && resume.practice===practice && resume.quick===quick){
      saved=resume;
      completed=initialDone=resume.completed;
      ratings=resume.ratings;
      mode=resume.mode;
      pageToken=resume.offset;
    }
    void loadCards();
    const timer = setInterval(() => {
      if (card && !loading && !saving && !document.hidden) elapsed++;
    },1000);
    return () => clearInterval(timer);
  });

  $effect(()=>{
    if(custom || loading || error || retrying) return;
    bookmark(owner,card?{deck:deck?.id??'',practice,quick,completed,ratings,ids:cards.map(c=>c.id),offset,revealed,mode}:null);
  });

  function clearUndo() {
    last = null;
    undoError = '';
  }

  function studyMore() {
    clearUndo();
    initialDone = completed = remaining = 0;
    elapsed = 0;
    ratings = [];
    missed = [];
    retrying = false;
    window.scrollTo(0, 0);
    void loadCards();
  }

  function retryMissed() {
    clearUndo();
    retrying = true;
    cards = missed;
    missed = [];
    elapsed = 0;
    ratings = [];
    completed = 0;
    window.scrollTo(0, 0);
  }

  async function toggleFlag() {
    if (!card || flagging || saving) return;
    const { noteId } = card;
    const flagged = !card.flagged;
    flagging = true;
    flagError = '';
    try {
      await noteClient.setNoteFlag({ id: noteId, flagged });
      const update = (c: ReviewCard) => c.noteId === noteId ? { ...c, flagged } : c;
      cards = cards.map(update);
      missed = missed.map(update);
      if (last) last = { ...last, card: update(last.card) };
    } catch {
      flagError = 'Could not update the flag. Try again.';
    } finally {
      flagging = false;
    }
  }

  function tutorEdit(id:string, front:string, back:string) {
    const update = (c:ReviewCard) => c.noteId === id ? {...c, fields:{...c.fields,front,back}} : c;
    cards = cards.map(update);
    missed = missed.map(update);
    if (last) last = {...last, card:update(last.card)};
  }

  function updateReviewedNote(note: Note) {
    const ids = clozeIds(note.fields.text || note.fields.front || note.fields.field_1 || '');
    function updated(c: ReviewCard) {
      if (c.noteId !== note.id) return c;
      if (c.cardType === 'cloze' && !ids.includes(Number(c.template.split('_')[1] ?? 1))) return null;
      return { ...c, fields: note.fields, flagged: false };
    }
    missed = missed.flatMap(c => updated(c) ?? []);
    if (last) {
      const current = updated(last.card);
      if (current) last = { ...last, card: current };
      else clearUndo();
    }
  }

  async function undo() {
    if (!last || practiceRound || loading || flagging || saving) return;
    const previous = last;
    undoing = saving = true;
    undoError = '';
    try {
      await reviewClient.undoReview({ reviewId: previous.id });
      cards = [previous.card, ...cards];
      completed--;
      remaining = 0;
      ratings[previous.rating]--;
      if (previous.rating === Rating.AGAIN) missed = missed.filter(c => c.id !== previous.card.id);
      error = flagError = '';
      revealed = true;
      clearUndo();
      window.scrollTo(0, 0);
    } catch (e) {
      if (e instanceof ConnectError && e.code === Code.FailedPrecondition) {
        last = null;
        undoError = 'That rating is no longer available to undo.';
      } else {
        undoError = 'Could not confirm undo. Try again.';
      }
    } finally {
      undoing = saving = false;
    }
  }

  function recordRating(rating: Rating) {
    ratings[rating] = (ratings[rating] ?? 0) + 1;
    if (rating === Rating.AGAIN) missed = [...missed, card];
  }

  async function advance(rating: Rating) {
    if (!card || !revealed || saving || flagging || loading) return;
    if (practiceRound) {
      recordRating(rating);
    } else {
      saving = true;
      error = '';
      try {
        const result = await reviewClient.submitReview({ cardId: card.id, rating, expectedDueAt:card.dueAt });
        clearUndo();
        if (result.reviewId) {
          const next = result.nextDueAt
            ? timestampDate(result.nextDueAt).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })
            : '';
          last = { card, rating, id: result.reviewId, next };
          recordRating(rating);
        } else {
          undoError = 'This card was already rated. Your schedule is unchanged.';
        }
      } catch {
        error = 'Could not confirm your rating. Choose it again to retry.';
        return;
      } finally {
        saving = false;
      }
    }
    flagError = '';
    completed++;
    revealed = false;
    const finished = !retrying && custom && (custom.count ? completed>=custom.count : left===0);
    cards = finished ? [] : cards.slice(1);
    window.scrollTo(0, 0);
    if (!cards.length && !finished && !retrying && (!practice || pageToken)) await loadCards();
  }

  function shortcut(e: KeyboardEvent) {
    if (document.querySelector('dialog[open]') || loading || saving || e.altKey || e.shiftKey) return;
    if (e.target instanceof Element && e.target.closest('input, textarea, select, [contenteditable], dialog, a')) return;
    if (last && e.key.toLowerCase() === 'z') {
      e.preventDefault();
      if (!e.repeat) void undo();
      return;
    }
    if (!card || e.ctrlKey || e.metaKey) return;
    if (e.repeat && (e.code === 'Space' || /^[1-4f]$/i.test(e.key))) return e.preventDefault();
    if (e.key.toLowerCase() === 'f') {
      e.preventDefault();
      void toggleFlag();
    } else if (e.code === 'Space' && !(e.target instanceof HTMLButtonElement)) {
      e.preventDefault();
      if (!revealed) revealed = true;
    } else if (revealed && /^[1-4]$/.test(e.key)) {
      e.preventDefault();
      void advance(grades[Number(e.key) - 1].value);
    }
  }
</script>

<svelte:window onkeydown={shortcut} />

{#snippet previousRating()}
  {#if last}
    <div class="mt-3 flex flex-wrap items-center justify-center gap-x-3 gap-y-1 text-sm">
      <span class="text-base-content/75" role="status">
        {grades[last.rating - 1].label}{#if last.next} · Next {last.next}{/if}
      </span>
      {#if last.rating === Rating.AGAIN}
        {#key last.card.id}<CardTutor card={last.card} missed onedit={tutorEdit}/>{/key}
      {/if}
      <button class="btn btn-ghost h-10 px-3 text-sm" aria-keyshortcuts="Z Control+z Meta+z"
        title="Undo last rating (Z)" disabled={saving || loading || flagging} onclick={undo}>
        <Undo size={15} /> {undoing ? 'Undoing…' : 'Undo'}
        <kbd aria-hidden="true" class="hidden rounded border border-current/30 px-1.5 sm:block">Z</kbd>
      </button>
    </div>
  {/if}
  {#if undoError}<p class="mt-2 text-center text-sm text-error" role="alert">{undoError}</p>{/if}
{/snippet}

<section class="trainer mx-auto max-w-3xl">
  <header class="mb-4 flex items-center justify-between gap-3">
    <a class="btn btn-ghost btn-sm -ml-2" href="/decks"><ArrowLeft size={17} /> Exit</a>
    <h1 class="truncate text-base font-semibold">{deck?.name ?? (custom ? custom.topic || (practice?'Focused practice':'Custom review') : quick ? 'Quick review' : 'Daily review')}</h1>
    <span class="shrink-0 text-sm font-medium tabular-nums text-base-content/70">
      {#if card && duration && !retrying}{completed} done · {left ? Math.floor(left/60)+':'+String(left%60).padStart(2,'0') : 'Last card'}
      {:else if card}{completed + 1} of {total}{:else}{completed} done{/if}
    </span>
  </header>

  {#if loading}
    <div class="grid min-h-64 place-items-center" role="status">
      <span class="loading loading-spinner loading-lg text-primary"></span><span class="sr-only">Loading cards</span>
    </div>
  {:else if !card && error}
    <div class="alert" role="alert">{error}<button class="btn btn-primary" onclick={loadCards}>Retry</button></div>
    {@render previousRating()}
  {:else if card}
    {const front = $derived((card.cardType === 'cloze' && card.fields.text) || card.fields.front || card.fields.field_1 || card.fields.text || '')}
    {const back = $derived(card.fields.back || card.fields.field_2 || '')}
    {const ids = $derived(clozeIds(front))}
    {const index = $derived(Number(card.template.split('_')[1] ?? 1))}
    {const active = $derived(ids.includes(index) ? index : ids[0])}
    <div class="mb-3 h-1.5 overflow-hidden rounded-full bg-base-300">
      <div class="h-full bg-primary motion-safe:transition-all" style:width={(duration && !retrying ? 100*(1-left/duration) : 100*completed/total) + '%'}></div>
    </div>
    <div class="mb-3 flex justify-end">
      <select class="select select-sm w-auto border-base-300 bg-base-100" aria-label="Study mode" bind:value={mode} disabled={saving} onchange={()=>revealed=false}>
        <option value="standard">Standard review</option>
        <option value="reverse">Reverse sides</option>
        <option value="listen">Listen first</option>
        <option value="write">Type answer</option>
      </select>
    </div>
    <div class="surface flex min-h-[min(48dvh,26rem)] flex-col rounded-3xl p-6 text-center sm:p-10">
      <div class="flex items-center justify-between gap-2">
        <p class="truncate text-left text-xs font-semibold tracking-widest text-primary uppercase">
          {deck ? (practiceRound ? 'Practice' : 'Scheduled review') : names.get(card.deckId) ?? 'Daily review'}
        </p>
        <button class={['btn btn-sm shrink-0', card.flagged ? 'btn-primary btn-soft' : 'btn-ghost']}
          aria-pressed={card.flagged} aria-keyshortcuts="F" title="Flag this note to edit after review (F)"
          disabled={saving || flagging} onclick={toggleFlag}>
          <Flag size={15} fill={card.flagged ? 'currentColor' : 'none'} />
          <span class="max-sm:sr-only">{card.flagged ? 'Flagged' : 'Flag for edit'}</span>
          <kbd aria-hidden="true" class="hidden rounded border border-current/30 px-1.5 sm:block">F</kbd>
        </button>
      </div>
      {#if practiceRound}
        <p class="mt-1 text-sm text-base-content/65">Practice ratings count for this round only.</p>
      {/if}
      <div class="my-auto py-6 [overflow-wrap:anywhere]" aria-live="polite" aria-atomic="true">
        {#key card.id+mode}
          <StudyPrompt {front} {back} {active} {mode} bind:revealed deckId={card.deckId} bind:rate/>
        {/key}
        {#if revealed}
          <div class="mt-5">{#key card.id}<CardTutor {card} onedit={tutorEdit}/>{/key}</div>
        {/if}
      </div>
    </div>

    <div class="sticky bottom-0 bg-base-200 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
      {#if flagError}<p class="mb-3 text-center text-error" role="alert">{flagError}</p>{/if}
      {#if error}<p class="mb-3 text-center text-error" role="alert">{error}</p>{/if}
      {#if !revealed}
        <button class="btn btn-primary btn-lg w-full" disabled={saving} onclick={() => revealed = true}>
          <Eye size={19} /> Show answer
          <kbd aria-hidden="true" class="ml-2 hidden rounded border border-current/40 px-2 py-0.5 text-xs sm:block">Space</kbd>
        </button>
      {:else}
        <p class="mb-3 text-center text-sm text-base-content/70">{saving ? 'Saving…' : 'How well did you remember?'}</p>
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
          {#each grades as grade, i}
            {const days = $derived(card.intervalDays[grade.value])}
            <button class="btn btn-soft relative h-16 flex-col gap-0.5 text-base-content {grade.style}"
              disabled={saving || flagging} onclick={() => advance(grade.value)}>
              <span class="text-base font-semibold">{grade.label}</span>
              {#if !practiceRound && days}
                <span class="text-sm font-medium tabular-nums text-base-content/80">
                  {Math.round(days * 10) / 10} {days === 1 ? 'day' : 'days'}
                </span>
              {/if}
              <kbd aria-hidden="true" class="absolute top-2 right-2 hidden rounded border border-current/25 px-1 text-xs sm:block">{i + 1}</kbd>
            </button>
          {/each}
        </div>
      {/if}
      {@render previousRating()}
    </div>
  {:else}
    <div class="surface rounded-3xl px-5 py-12 text-center">
      <CheckCircle2 class="mx-auto mb-5 text-success" size={46} />
      <h2 class="text-3xl font-semibold tracking-tight">
        {#if deck && !deck.cardCount}Add your first card
        {:else if custom && !completed}No matching cards
        {:else if practiceRound}Practice complete
        {:else if custom}Session complete
        {:else if remaining}Session complete
        {:else}All caught up{/if}
      </h2>
      <p class="mt-3 text-base-content/70" role="status">
        {#if completed}
          {completed} {completed === 1 ? 'card' : 'cards'} {practiceRound ? 'practiced' : 'reviewed'}.
          {#if practiceRound}Your schedule is unchanged.{/if}
        {:else if !remaining && (!deck || deck.cardCount)}
          {custom ? "Try another topic or focus." : "No cards due right now."}
        {/if}
        {#if remaining}
          <strong class="text-base-content">{remaining} {remaining === 1 ? 'card' : 'cards'} still due.</strong>
        {/if}
      </p>
      {#if completed}
        {#if recall}
          <p class="mt-2 text-sm text-base-content/70">{Math.round(100*(recall-(ratings[1]||0))/recall)}% recalled · {Math.floor(elapsed/60)}m {elapsed%60}s · {Math.round(elapsed/recall)}s per rating</p>
        {/if}
        <dl class="mx-auto mt-6 grid max-w-sm grid-cols-4 divide-x divide-base-300 rounded-2xl bg-base-200 py-3">
          {#each grades as grade}
            <div class="flex flex-col-reverse">
              <dt class="text-xs text-base-content/70">{grade.label}</dt>
              <dd class="text-xl font-semibold tabular-nums">{ratings[grade.value] ?? 0}</dd>
            </div>
          {/each}
        </dl>
      {/if}
      {@render previousRating()}
      <div class="mt-7 flex flex-wrap items-center justify-center gap-3">
        {#if remaining}
          <button class="btn btn-primary" disabled={saving} onclick={studyMore}>Study {quick ? Math.min(10, remaining) : remaining} more</button>
        {/if}
        {#if custom}<a class="btn btn-soft" href="/review">Choose another session</a>{/if}
        {#if missed.length}
          <button class={['btn btn-primary', { 'btn-soft': remaining > 0 }]} disabled={saving} onclick={retryMissed}>Retry missed cards</button>
        {/if}
        {#if next}
          <a class="btn btn-soft btn-primary max-w-full" href="/review?deck={next.id}"><span class="truncate">Study {next.name}</span></a>
        {/if}
        {#if deck}
          {#if !practice && deck.cardCount > deck.suspendedCount}
            <a class="btn btn-soft" href="/review?deck={deck.id}&practice=1">Practice all cards</a>
          {/if}
          <a class="btn btn-ghost" href="/decks/{deck.id}">{deck.cardCount ? 'Back to deck' : 'Add note'}</a>
        {:else}
          {#if remaining > 10}
            <a class="btn btn-soft" href="/review?session=all">Review all {remaining}</a>
          {/if}
          <a class="btn btn-ghost" href="/decks">Finish</a>
        {/if}
      </div>
    </div>
    <FlaggedNotes {decks} deckId={deck?.id} onresolved={updateReviewedNote}
      onrefresh={() => { if (!practice && !cards.length) remaining = due; }} />
  {/if}
</section>


<style>
  @media (min-width: 1100px) {
    .trainer:has(:global(.tutor-panel[open])) {
      margin-left: 0;
      max-width: calc(100% - 31rem);
    }
  }
</style>
