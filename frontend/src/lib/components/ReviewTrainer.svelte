<script lang="ts">
  import {notify} from '#lib/notice.svelte.ts';
  import { onMount, untrack } from 'svelte';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { timestampDate } from '@bufbuild/protobuf/wkt';
  import Undo from '@lucide/svelte/icons/undo';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import CheckCircle2 from '@lucide/svelte/icons/circle-check';
  import NoteEditor from './NoteEditor.svelte';
  import Pencil from '@lucide/svelte/icons/pencil';
  import Keyboard from '@lucide/svelte/icons/keyboard';
  import Flag from '@lucide/svelte/icons/flag';
  import Celebration from './Celebration.svelte';
  import StreakGain from './StreakGain.svelte';
  import CardTutor from './CardTutor.svelte';
  import FlaggedNotes from './FlaggedNotes.svelte';
  import type { Note } from '$api/note/v1/note_pb.js';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { Rating, ReviewCardFilter, type ReviewCard } from '$api/review/v1/review_pb.js';
  import { deckClient, noteClient, reviewClient } from '#lib/api/client.ts';
  import { clozeIds } from '#lib/cloze.ts';
  import {layoutOf} from '#lib/templates.ts';
  import StudyPrompt from './StudyPrompt.svelte';
  import { page } from '$app/state';
  import { Progress } from '#lib/progress.svelte.ts';
  import { bookmark, parseBookmark, type Bookmark, type CustomSession } from '#lib/library.ts';
  import { blend, clock, requeue, restoreQueue } from '#lib/session.ts';
  import { grades } from '#lib/ratings.ts';
  import RatingBar from './RatingBar.svelte';
  import { swipe } from '#lib/swipe.ts';
  const owner=$derived(page.data.user!.id);
  let editing=$state.raw<Note>();
  let help:HTMLDialogElement;
  let mode=$state('standard');
  let rate=$state(1);
  let offset=$state('');
  let saved:Bookmark|undefined;
  const sync=new Progress('study');
  let typed=$state('');

  let { deck, decks, practice, quick, custom }: {
    custom: CustomSession | null;
    deck?: Deck;
    decks: Deck[];
    practice: boolean;
    quick: boolean;
  } = $props();
  const next = $derived(deck && decks.find(d => d.id !== deck.id && d.dueCount));
  const names = $derived(new Map(decks.map(d => [d.id, d.name])));
  const due = $derived(deck?.dueCount ?? decks.reduce((sum, d) => sum + d.dueCount, 0));
  let cards = $state.raw<ReviewCard[]>([]);
  let missed = $state.raw<ReviewCard[]>([]);
  let retrying = $state(false);
  let pageToken = $state('');
  let completed = $state(0);
  let initialDone=$state(0);
  let remaining = $state(0);
  let last = $state.raw<{ card: ReviewCard; rating: Rating; id: bigint; next: string; paused?: boolean } | null>(null);
  let undoError = $state('');
  let undoing = $state(false);
  let ratings = $state<number[]>([]);
  let revealed = $state(false);
  let loading = $state(true);
  let flagging = $state(false);
  let flagError = $state('');
  let saving = $state(false);
  let error = $state('');
  const smart = $derived(custom?.focus === 'smart');
  const card = $derived(cards[0]);
  // Smart sessions mix due cards with practice: early refreshers and second tries.
  const practiceRound = $derived(practice || retrying || (smart && !!card && !card.isDue));
  let refreshers: ReviewCard[] | undefined;
  const retries = new Map<string, number>();
  // Cards set aside while a smart session asks whether to stop or continue.
  let parked = $state.raw<ReviewCard[]>();
  // Added when the learner continues: seconds for a time goal, cards for a card goal.
  let extra = $state(0);
  const cardGoal = $derived(custom?.count ? custom.count + extra : 0);
  let elapsed = $state(0);
  const duration = $derived(custom?.minutes ? custom.minutes*60 + extra : 0);
  const left = $derived(Math.max(0,duration-elapsed));
  const recall = $derived(ratings.reduce((sum,n) => sum+(n||0),0));
  const total = $derived(smart && cardGoal && !retrying ? cardGoal : quick || retrying || custom
    ? completed + cards.length
    : Math.max(completed + cards.length, practice && deck ? deck.cardCount - deck.suspendedCount : due+initialDone));
  const checkingRemaining = $derived(quick && completed === 10 && !retrying);

  async function restoreExtras(b:Bookmark) {
    const ids=[...new Set([...(b.missed??[]),...(b.retrying||smart?b.ids:[]),...(b.last?[b.last.card]:[])])];
    const byId=new Map<string,ReviewCard>();
    for(let i=0;i<ids.length;i+=100){
      const res=await reviewClient.getCards({ids:ids.slice(i,i+100)});
      for(const row of res.cards) byId.set(row.id,row);
    }
    missed=(b.missed??[]).flatMap(id=>byId.get(id)??[]);
    const prior=b.last && byId.get(b.last.card);
    if(b.last && prior) last={...b.last,id:BigInt(b.last.id),card:prior};
    if(b.retrying) cards=b.ids.flatMap(id=>byId.get(id)??[]);
    return byId;
  }

  async function loadSmart(restored?:Map<string,ReviewCard>) {
    const query = {deckIds:custom?.decks, focus:'smart'};
    const [due, early] = await Promise.all([
      reviewClient.getCards({...query, limit:50, filter:ReviewCardFilter.DUE}),
      refreshers ? undefined : reviewClient.getCards({...query, limit:20, filter:ReviewCardFilter.NOT_DUE})
    ]);
    const pool = refreshers ?? early?.cards ?? [];
    if (saved && restored) {
      const { ids } = saved;
      cards = restoreQueue(ids, due.cards, restored);
      refreshers = pool.filter(c => !ids.includes(c.id));
      restoreAnswer(saved);
    } else ({ cards, rest: refreshers } = blend(due.cards, pool));
  }

  async function loadCards() {
    loading = true;
    error = '';
    try {
      const restored = saved && await restoreExtras(saved);
      if (retrying) {
        if (saved) restoreAnswer(saved);
        return;
      }
      if (smart) return await loadSmart(restored);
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
        restoreAnswer(saved);
      }
    } catch {
      error = checkingRemaining
        ? 'Reviews saved. Retry to check how many cards remain.'
        : 'Could not load your cards. Check your connection and retry.';
    } finally {
      loading = false;
    }
  }

  function restoreAnswer(b:Bookmark) {
    const same=cards[0]?.id===b.ids[0];
    revealed=same && b.revealed;
    typed=same && mode==='write'?b.typed??'':'';
    saved=undefined;
  }

  onMount(() => {
    let disposed=false;
    void sync.load().then(payload=>{
      if(disposed) return;
      const resume=page.url.searchParams.has('resume') && (payload===undefined?bookmark(owner):parseBookmark(payload));
      if(resume && resume.deck===(deck?.id??'') && resume.practice===practice && resume.quick===quick
        && JSON.stringify(resume.custom??null)===JSON.stringify(custom)){
        saved=resume;
        completed=initialDone=resume.completed;
        ratings=resume.ratings;
        mode=resume.mode;
        elapsed=resume.elapsed ?? 0;
        extra=resume.extra ?? 0;
        pageToken=resume.offset;
        retrying=!!resume.retrying;
      }
      void loadCards();
    });
    const timer = setInterval(() => {
      if (card && !loading && !saving && !editing && !help.open && !document.hidden) elapsed++;
    },1000);
    return () => {disposed=true;clearInterval(timer)};
  });

  function checkpoint() {
    if(loading || saving || error) return;
    const base={deck:deck?.id??'',practice,quick,custom,mode,offset};
    const value:Bookmark|null=card?{
      ...base,completed,ratings,ids:cards.map(c=>c.id),revealed,typed,retrying,
      missed:missed.map(c=>c.id),elapsed:untrack(()=>elapsed),extra,
      last:last?{card:last.card.id,id:String(last.id),rating:last.rating,next:last.next}:undefined
    }:missed.length?{
      ...base,completed:0,ratings:[],ids:missed.map(c=>c.id),revealed:false,retrying:true
    }:null;
    bookmark(owner,value);
    sync.save(value?JSON.stringify(value):'',typed && !revealed?300:0);
  }
  $effect(checkpoint);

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

  function keepGoing(amount: number) {
    extra += cardGoal ? amount : amount*60 + Math.max(0, elapsed-duration);
    cards = parked ?? [];
    parked = undefined;
    window.scrollTo(0, 0);
    if (!cards.length) void loadCards();
  }

  function retryMissed() {
    clearUndo();
    parked = undefined;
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
    function mark(flagged:boolean){
      const update = (c: ReviewCard) => c.noteId === noteId ? { ...c, flagged } : c;
      cards = cards.map(update);
      missed = missed.map(update);
      if (last) last = { ...last, card: update(last.card) };
    }
    mark(flagged);
    try {
      await noteClient.setNoteFlag({ id: noteId, flagged });
      notify(flagged?'Flagged for editing':'Flag removed');
    } catch {
      mark(!flagged);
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

  async function editCard() {
    if(!card || saving || flagging || editing) return;
    saving=true;
    flagError='';
    try {
      const {note}=await noteClient.getNote({id:card.noteId});
      if(!note || note.suspended || note.deckId!==card.deckId) throw Error();
      editing=note;
    } catch {
      flagError='Could not open this note. Check your connection or reload the session.';
    } finally {saving=false}
  }

  function updateReviewedNote(note: Note) {
    editing=undefined;
    const ids = clozeIds(note.fields.text || note.fields.front || note.fields.field_1 || '');
    function updated(c: ReviewCard) {
      if (c.noteId !== note.id) return c;
      if ((c.template==='reverse'||c.template==='listen') && !layoutOf(note.fields.orin_layout)?.[c.template])return null;
      if (c.cardType === 'cloze' && !ids.includes(Number(c.template.split('_')[1] ?? 1))) return null;
      return { ...c, fields: note.fields, flagged: false };
    }
    cards = cards.flatMap(c => updated(c) ?? []);
    missed = missed.flatMap(c => updated(c) ?? []);
    if (last) {
      const current = updated(last.card);
      if (current) last = { ...last, card: current };
      else clearUndo();
    }
  }

  async function undo() {
    if (!last || practice || retrying || loading || flagging || saving) return;
    const previous = last;
    undoing = saving = true;
    undoError = '';
    try {
      await reviewClient.undoReview({ reviewId: previous.id });
      typed='';
      cards = [previous.card, ...(parked ?? cards).filter(c => c.id !== previous.card.id)];
      parked = undefined;
      retries.delete(previous.card.id);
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

  function recordRating(rating: Rating, current=card) {
    ratings[rating] = (ratings[rating] ?? 0) + 1;
    if (rating === Rating.AGAIN) missed = [...missed.filter(c => c.id !== current.id), current];
    else if (smart) missed = missed.filter(c => c.id !== current.id);
  }

  async function advance(rating: Rating) {
    if (!card || !revealed || saving || flagging || loading) return;
    const previous=cards;
    const rated=card;
    const previousText=typed;
    const ahead=!practiceRound && cards.length>1 && !custom;
    if (practiceRound) {
      clearUndo();
      recordRating(rating);
    } else {
      saving = true;
      error = '';
      try {
        if(ahead){
          revealed=false;typed='';completed++;cards=previous.slice(1);
          window.scrollTo(0,0);
        }
        const result = await reviewClient.submitReview({ cardId: rated.id, rating, expectedDueAt:rated.dueAt });
        clearUndo();
        if (result.reviewId) {
          const next = result.nextDueAt && !result.paused
            ? timestampDate(result.nextDueAt).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' })
            : '';
          last = { card:rated, rating, id: result.reviewId, next, paused: result.paused };
          recordRating(rating,rated);
        } else {
          undoError = 'This card was already rated. Your schedule is unchanged.';
        }
      } catch {
        if(ahead){cards=previous;completed--;typed=previousText;revealed=true}
        notify('Rating not confirmed',true);
        error = 'Could not confirm your rating. Choose it again to retry.';
        return;
      } finally {
        saving = false;
      }
    }
    flagError = '';
    if(ahead){
      if (last?.paused) cards = cards.filter(c => c.noteId !== rated.noteId);
      return;
    }
    typed='';
    completed++;
    revealed = false;
    const finished = !retrying && custom && (cardGoal ? completed>=cardGoal : left===0);
    let queue = cards.slice(1);
    if (smart && !retrying && rating === Rating.AGAIN) {
      const count = retries.get(rated.id) ?? 0;
      queue = requeue(queue, rated, count);
      retries.set(rated.id, count+1);
    }
    if (last?.paused && last.card.id === rated.id) {
      // The whole note is set aside, including siblings still in the queue.
      queue = queue.filter(c => c.noteId !== rated.noteId);
      missed = missed.filter(c => c.noteId !== rated.noteId);
    }
    if (smart && finished) parked = queue;
    cards = finished ? [] : queue;
    window.scrollTo(0, 0);
    if (!cards.length && !finished && !retrying && (!practice || pageToken)) await loadCards();
  }

  function shortcut(e: KeyboardEvent) {
    if (document.querySelector('dialog:modal') || loading || saving || e.isComposing || e.altKey) return;
    if (e.target instanceof Element && e.target.closest('input, textarea, select, [contenteditable], dialog, a')) return;
    if (e.key==='?' && !e.ctrlKey && !e.metaKey) {
      e.preventDefault();
      if(!e.repeat) help.showModal();
      return;
    }
    if(e.shiftKey) return;
    if (last && (e.key.toLowerCase() === 'z' || (!e.ctrlKey && !e.metaKey && e.key.toLowerCase()==='u'))) {
      e.preventDefault();
      if (!e.repeat) void undo();
      return;
    }
    if (!card || e.ctrlKey || e.metaKey) return;
    if (e.repeat && (e.code === 'Space' || /^[1-4fe]$/i.test(e.key))) return e.preventDefault();
    if(e.key.toLowerCase()==='e') {
      e.preventDefault();
      void editCard();
    } else if (e.key.toLowerCase() === 'f') {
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

<dialog class="modal" bind:this={help} aria-label="Review shortcuts">
  <div class="modal-box max-w-sm">
    <h2 class="text-xl font-semibold">Review shortcuts</h2>
    <dl class="my-4 divide-y divide-base-300">
      {#each [['Space','Show answer'],['1 – 4','Again · Hard · Good · Easy'],['E','Edit note'],['F','Toggle flag'],['U / Z','Undo last scheduled rating'],['?','Show shortcuts']] as [key,label]}
        <div class="flex items-center justify-between gap-3 py-2 text-sm"><dt>{label}</dt><dd><kbd class="kbd kbd-sm">{key}</kbd></dd></div>
      {/each}
    </dl>
    <form method="dialog" class="text-right"><button class="btn btn-primary btn-sm">Close</button></form>
  </div>
</dialog>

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
  {#if last?.paused}
    <p class="mt-2 text-center text-sm text-base-content/75" role="status">This one keeps slipping away, so it’s set aside for a rewrite. Find it under Flagged.</p>
  {/if}
  {#if undoError}<p class="mt-2 text-center text-sm text-error" role="alert">{undoError}</p>{/if}
{/snippet}

<svelte:document onvisibilitychange={()=>{if(document.hidden && card && duration) checkpoint()}}/>
<section class="trainer mx-auto max-w-3xl motion-safe:transition-[max-width]">
  <header class="mb-3 flex items-center justify-between gap-3">
    <a class="btn btn-ghost btn-sm -ml-2" href="/decks" onclick={()=>{if(duration) checkpoint()}}><ArrowLeft size={17} /> Exit</a>
    <h1 class="truncate text-base font-semibold">{deck?.name ?? (smart ? (custom?.decks?.length===1 && names.get(custom.decks[0])) || 'Study session' : custom ? custom.topic || (custom.focus==='coach'?'Coach picks':practice?'Focused practice':'Custom review') : quick ? 'Quick review' : 'Daily review')}</h1>
    <span class="shrink-0 text-sm font-medium tabular-nums text-base-content/70">
      {#if card && smart && !retrying}<span role="timer" aria-label="Time studied">{clock(elapsed)}</span> {cardGoal ? '· '+(completed+1)+' of '+cardGoal : '/ '+Math.round(duration/60)+' min'}
      {:else if card && duration && !retrying}{completed} done · {left ? clock(left) : 'Last card'}
      {:else if card}{completed + 1} of {total}{:else}{completed} done{/if}
    </span>
  </header>
  {#if sync.warning}
    <p class="mb-3 text-center text-sm" role="status">{sync.warning} <a class="link" href="/decks">Back to decks</a></p>
  {/if}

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
    <div class="mb-5 h-1 overflow-hidden rounded-full bg-base-300">
      <div class="h-full bg-primary motion-safe:transition-all" style:width={(duration && !retrying ? 100*(1-left/duration) : 100*completed/total) + '%'}></div>
    </div>
    {#if editing}
      <NoteEditor note={editing} active={editing.cardTypeId==='cloze'?index:undefined} oncancel={()=>editing=undefined} onsaved={updateReviewedNote}/>
    {/if}
    <div inert={saving && !editing} {@attach swipe(revealed, advance, ()=>revealed=true)} class="surface flex min-h-[min(53dvh,29rem)] flex-col rounded-3xl p-4 text-center shadow-none sm:px-8 sm:py-6">
      <div class="flex items-center justify-between gap-2">
        <select class="select select-sm max-w-[55%] w-auto border-transparent bg-base-200 font-medium" aria-label="Study mode" bind:value={mode} disabled={saving} onchange={()=>{revealed=false;typed=''}}>
        <option value="standard">{card.template==='reverse'?'Reverse card':card.template==='listen'?'Listening card':'Standard review'}</option>
        <option value="reverse">Reverse sides</option>
        <option value="listen">Listen first</option>
        <option value="write">Type answer</option>
      </select>
        <div class="flex shrink-0 gap-1">
        <button class="btn btn-ghost btn-sm" aria-label="Edit note" title="Edit note (E)" aria-keyshortcuts="E" disabled={saving||flagging} onclick={editCard}>
          <Pencil size={15}/><span class="max-sm:sr-only">Edit</span>
        </button>
        <button class={['btn btn-sm shrink-0', card.flagged ? 'btn-primary btn-soft' : 'btn-ghost']}
          aria-pressed={card.flagged} aria-keyshortcuts="F" title="Flag this note to edit after review (F)"
          disabled={saving || flagging} onclick={toggleFlag}>
          <Flag size={15} fill={card.flagged ? 'currentColor' : 'none'} />
          <span class="max-sm:sr-only">{card.flagged ? 'Flagged' : 'Flag for edit'}</span>
          <kbd aria-hidden="true" class="hidden rounded border border-current/30 px-1.5 sm:block">F</kbd>
        </button>
        </div>
      </div>
      {#if !deck}<p class="mt-3 truncate text-sm font-medium text-primary">{names.get(card.deckId) ?? 'Daily review'}</p>{/if}
      {#if practiceRound}<p class="mt-2 text-xs text-base-content/65">{smart && !retrying ? 'Another look · your schedule stays the same' : 'Practice · ratings count for this round only'}</p>{/if}
      <div class="my-auto min-w-0 py-6 [overflow-wrap:anywhere] sm:py-9">
        {#key card.id+mode}
          <StudyPrompt fields={card.fields} template={card.template} {front} {back} {active} {mode} bind:typed bind:revealed deckId={card.deckId} bind:rate/>
        {/key}
        {#if revealed}
          {#if card.fields.source}
            {#key card.id}
              <details class="mx-auto mt-4 max-w-xl rounded-xl bg-base-200 p-3 text-left text-sm">
                <summary class="cursor-pointer font-medium">Source · {card.fields.source}</summary>
                {#if card.fields.source_excerpt}<p dir="auto" class="mt-2 max-h-64 overflow-auto whitespace-pre-wrap leading-relaxed">{card.fields.source_excerpt}</p>{/if}
                {#if /^https?:\/\//i.test(card.fields.source_url??'')}<a class="link mt-2 inline-block" href={card.fields.source_url} target="_blank" rel="noopener noreferrer">Open website ↗</a>{/if}
              </details>
            {/key}
          {/if}

        {/if}
      </div>
      <div class="flex items-center justify-between gap-2">
        <div class="flex items-center gap-1">
        <button class="btn btn-square btn-ghost btn-sm" aria-label="Review shortcuts" title="Shortcuts (?)" aria-keyshortcuts="?" onclick={()=>help.showModal()}><Keyboard size={18}/></button>
        <span class="text-xs text-base-content/65" title="Study progress in this account">{sync.status}</span>

        </div>
        {#if revealed}{#key card.id}<CardTutor {card} dock onedit={tutorEdit}/>{/key}{/if}
      </div>
    </div>

    <div class="sticky bottom-0 z-10 bg-base-200 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
      {#if flagError}<p class="mb-3 text-center text-error" role="alert">{flagError}</p>{/if}
      {#if error}<p class="mb-3 text-center text-error" role="alert">{error}</p>{/if}
      <RatingBar {card} bind:revealed {saving} {flagging} {practiceRound} {advance}/>
      {@render previousRating()}
    </div>
  {:else}
    <div class="surface relative rounded-3xl px-5 py-12 text-center">
      {#if completed}<Celebration/>{:else}<CheckCircle2 class="mx-auto mb-5 text-success" size={46} />{/if}
      <h2 class="text-3xl font-semibold tracking-tight">
        {#if deck && !deck.cardCount}Add your first card
        {:else if parked}Goal reached. Nice work!
        {:else if smart && !retrying}All caught up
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
          {smart ? "Nothing needs your attention right now." : custom ? "Try another topic or focus." : "No cards due right now."}
        {/if}
        {#if smart && !retrying && missed.length}
          {missed.length} still {missed.length === 1 ? 'needs' : 'need'} practice and will come back soon.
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
        <StreakGain {owner}/>
      {/if}
      {@render previousRating()}
      <div class="mt-7 flex flex-wrap items-center justify-center gap-3">
        {#if parked}
          <a class="btn btn-primary" href="/decks">Done for today</a>
          <button class="btn btn-soft" disabled={saving} onclick={()=>keepGoing(5)}>5 more {cardGoal ? 'cards' : 'minutes'}</button>
          <button class="btn btn-soft" disabled={saving} onclick={()=>keepGoing(10)}>10 more {cardGoal ? 'cards' : 'minutes'}</button>
        {/if}
        {#if remaining}
          <button class="btn btn-primary" disabled={saving} onclick={studyMore}>Study {quick ? Math.min(10, remaining) : remaining} more</button>
        {/if}
        {#if custom && !parked}<a class="btn btn-soft" href="/review">Choose another session</a>{/if}
        {#if missed.length}
          <button class={['btn btn-primary', { 'btn-soft': remaining > 0 || parked }]} disabled={saving} onclick={retryMissed}>Retry missed cards</button>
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
          {#if !parked}<a class="btn btn-ghost" href="/decks">Finish</a>{/if}
        {/if}
      </div>
    </div>
    <FlaggedNotes {decks} deckId={deck?.id} onresolved={updateReviewedNote}
      onrefresh={() => { if (!practice && !cards.length) remaining = due; }} />
  {/if}
</section>


<style>
  @media (min-width: 1100px) {
    .trainer:has(:global(.tutor-docked[open])) {
      max-width: min(48rem, calc(100vw - 29rem));
      position: relative;
      right: max(0px, min(12.5rem, (102rem - 100vw) / 2));
    }
  }
</style>
