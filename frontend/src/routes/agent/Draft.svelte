<script lang="ts">
  import {layoutOf} from '#lib/templates.ts';
  import TemplateFace from '#lib/components/TemplateFace.svelte';
  import CardCheck from './CardCheck.svelte';
  import { concern } from '#lib/quality.ts';
  import ClozePrompt from '#lib/components/ClozePrompt.svelte';
  import { clozeIds } from '#lib/cloze.ts';
  import CardText from '#lib/components/CardText.svelte';
  import { Progress } from '#lib/progress.svelte.ts';
  import { tick, untrack, onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { Code, ConnectError } from '@connectrpc/connect';
  import { agentClient, noteClient } from '#lib/api/client.ts';
  import { closest, question } from '#lib/duplicates.ts';
  import { promptParts } from '#lib/cloze.ts';
  import { isActive, refreshJobs } from '#lib/agent.svelte.ts';
  import Check from '@lucide/svelte/icons/check';
  import X from '@lucide/svelte/icons/x';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import type { Job, Model, DraftCard } from '$api/agent/v1/agent_pb.js';

  let { job, model, reviewed, reload, onjob }: {
    job: Job; model: Model | null; reviewed: (job: Job) => void; reload: () => void; onjob?:(id:string)=>void;
  } = $props();
  const key = untrack(() => 'draft-' + job.id);
  const sync=new Progress(untrack(()=>'draft/'+job.id));
  let loaded=$state(false);
  const ready = $derived(!isActive(job));
  const editable = (c: DraftCard) => ({ front:c.front, back:c.back, fields:{...c.fields} });
  const fresh = () => ({ version:job.reviewVersion, title:job.title, cards:job.cards.map(editable) });

  function initial() {
    const draft = fresh();
    try {
      const saved = JSON.parse(sessionStorage.getItem(key) ?? 'null') as typeof draft | null;
      if (saved && (saved.version ?? 0) === job.reviewVersion && saved.cards.length <= draft.cards.length) {
        draft.title = saved.title;
        draft.cards.splice(0, saved.cards.length, ...saved.cards);
      }
    } catch { /* Storage may be disabled. */ }
    return draft;
  }
  let draft = $state(untrack(initial));
  let description = $state(untrack(() => job.suggestedDescription || job.description));
  let expanded = $state(-1);
  let list = $state<HTMLDivElement>();
  let saving = $state(false);
  let refining = $state(false);
  let request = $state('');
  let feedback = $state('');
  let refineError = $state('');
  let error = $state('');
  let storageWarning = $state(false);
  const layout=$derived(layoutOf(job.layout));
  const approved = $derived(job.cards.filter(c => c.decision === 'approved').length);
  const rejected = $derived(job.cards.filter(c => c.decision === 'rejected').length);
  const prompt = $derived(request.trim() + (rejected && feedback.trim() ? '\n\nFeedback on rejected cards: ' + feedback.trim() : ''));
  const busy = $derived(saving || refining);
  const canRefine = $derived(ready && !!request.trim() && prompt.length <= 4000 && !busy && model?.status === 'ready'
    && draft.cards.every((c,i) => job.cards[i]?.decision === 'rejected' || (c.front.trim() && c.back.trim())));
  const edited = (i:number) => draft.cards[i].front !== job.cards[i].front || draft.cards[i].back !== job.cards[i].back ||
    Object.keys(draft.cards[i].fields??{}).some(k=>draft.cards[i].fields[k] !== job.cards[i].fields[k]);
  let pendingOnly = $state(untrack(() => page.url.searchParams.has('inbox')));
  const destination = $derived(job.destination);
  let deck = $state.raw<ReturnType<typeof question>[]>([]);
  let checking = $state(!!untrack(() => job.destination));
  let unavailable = $state(false);
  let refresh = $state(0);
  $effect(() => {
    const deckId = destination;
    if (!deckId) return;
    refresh;
    const controller = new AbortController();
    checking = true;
    unavailable = false;
    noteClient.listNotes({ deckId }, { signal:controller.signal, timeoutMs:10000 }).then(({notes}) => {
      if (controller.signal.aborted) return;
      deck = notes.map(({id,fields}) => {
        const front = fields.front || fields.text || fields.field_1 || '';
        return question({id, front: promptParts(front).map(p => p.text).join(''), back: fields.back || fields.field_2 || ''});
      });
    }).catch(() => {
      if (!controller.signal.aborted) unavailable = true;
    }).finally(() => {
      if (!controller.signal.aborted) checking = false;
    });
    return () => controller.abort();
  });
  const pending = $derived(draft.cards.flatMap((card, i) => job.cards[i]?.decision ? [] :
    [{...question({...card, id:job.cards[i]?.noteId}), number:i+1}]));
  const matches = $derived(new Map(pending.map(c => {
    const other = closest(c, deck, pending);
    return [c.number - 1, other && {...other, exact:other.key === c.key}];
  })));
  const issues = $derived(draft.cards.map(c => concern(c.front,c.back,job.cloze)));
  const held = (i:number) => issues[i] || matches.get(i);
  const clear = $derived(pending.filter(c => !held(c.number - 1)).length);
  const visible = $derived(draft.cards.flatMap((_,i) => pendingOnly && job.cards[i]?.decision ? [] : [i]));

  async function shortcut(e: KeyboardEvent, i: number) {
    if (busy || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey || e.repeat || e.isComposing) return;
    const k = e.key.toLowerCase();
    if (!['a','r','e','arrowup','arrowdown'].includes(k)) return;
    e.preventDefault();
    if (k === 'e') {
      expanded = i;
      await tick();
      list?.querySelector('textarea')?.focus();
      return;
    }
    if (k === 'a' || k === 'r') {
      if (job.cards[i].decision || !await decide(k === 'a' ? 'approve' : 'reject', i)) return;
      await tick();
    }
    const target = k === 'arrowup' ? visible.findLast(n => n < i) ?? i : visible.find(n => n > i) ?? visible.at(-1);
    list?.querySelector<HTMLButtonElement>(target === undefined ? 'button' : `[data-card="${target}"]`)?.focus();
  }

  $effect.pre(() => {
    const cards = job.cards;
    if (draft.version !== job.reviewVersion) {
      refresh = untrack(() => refresh + 1);
      draft = fresh();
      description = job.suggestedDescription || job.description;
      return;
    }
    const count = untrack(() => draft.cards.length);
    if (cards.length <= count) return;
    const follow = list && expanded < 0 && !list.contains(document.activeElement) && list.scrollHeight - list.scrollTop - list.clientHeight < 16;
    draft.cards.push(...cards.slice(count).map(editable));
    if (follow) void tick().then(() => list?.scrollTo(0, list.scrollHeight));
  });
  $effect(() => {
    try { sessionStorage.setItem(key,JSON.stringify(draft)); } catch { storageWarning = true; }
  });

  // The job already persists generated cards. Only sync unsent changes.
  function changes() {
    const edits=draft.cards.flatMap((c,i)=>job.cards[i] && edited(i)?[{i,...c}]:[]);
    return {version:draft.version,title:draft.title,description,request,feedback,edits};
  }
  onMount(()=>{
    const before=JSON.stringify(changes());
    void sync.load().then(payload=>{
      if(payload!==undefined && before===JSON.stringify(changes())){
        const saved=JSON.parse(payload||'null') as ReturnType<typeof changes>|null;
        draft=fresh();
        if(saved?.version===job.reviewVersion && Array.isArray(saved.edits)
          && [saved.title,saved.description,saved.request,saved.feedback].every(v=>typeof v==='string')){
          draft.title=saved.title;
          description=saved.description;
          request=saved.request;
          feedback=saved.feedback;
          for(const edit of saved.edits){
            if(edit && Number.isInteger(edit.i) && draft.cards[edit.i] && typeof edit.front==='string' && typeof edit.back==='string')
              draft.cards[edit.i]={front:edit.front,back:edit.back,fields:edit.fields??{}};
          }
        }
      }
      loaded=true;
    });
  });
  $effect(()=>{
    if(!loaded || draft.version!==job.reviewVersion) return;
    const value=changes();
    const dirty=value.edits.length || request || feedback || value.title!==job.title || description!==(job.suggestedDescription||job.description);
    sync.save(dirty?JSON.stringify(value):'');
  });

  async function decide(action:'approve'|'reject'|'description', index?:number) {
    if (busy) return;
    const approve = action === 'approve';
    if (approve && index === undefined && (checking || unavailable)) return;
    const changes = action === 'description' ? [] : draft.cards.flatMap((c,i) => {
      if (index === undefined && (job.cards[i].decision || (approve && held(i)))) return [];
      if (index !== undefined && i !== index) return [];
      if (approve ? job.cards[i].decision === 'approved' && !edited(i) : job.cards[i].decision === 'rejected') return [];
      return [{number:i+1,approve,front:c.front.trim(),back:c.back.trim(),fields:c.fields}];
    });
    if (!changes.length && action !== 'description') return;
    error = '';
    if (approve && !job.destination && !draft.title.trim()) {error = 'Choose a name for your deck.'; return;}
    const missing = changes.find(c => approve && (!c.front || !c.back));
    if (missing) {expanded = missing.number - 1; error = 'Fill both sides of card ' + missing.number + '.'; return;}
    if(approve && job.cloze && changes.some(c=>clozeIds(c.front).join()!=='1'||c.front.split('{{c1::').length!==2)){
      error='Each cloze needs one complete {{c1::answer}} in its sentence.';return;
    }
    saving = true;
    try {
      const result = await agentClient.reviewJob({
        id:job.id, reviewVersion:job.reviewVersion, changes:changes.slice(0,100), title:draft.title.trim(),
        description: action === 'description' || (!job.destination && approve) ? description.trim() : undefined,
      });
      // Keep other unsaved text edits as more cards arrive.
      draft.version = result.reviewVersion;
      const updated = new Map(deck.map(c => [c.id, c]));
      for (const change of changes.slice(0,100)) {
        const i = change.number-1;
        const prev = job.cards[i], saved = result.cards[i];
        draft.cards[i] = editable(saved);
        const id = saved.appliedNoteId || prev.appliedNoteId;
        if (saved.appliedNoteId) updated.set(id, question({id, ...editable(saved)}));
        else if (prev.appliedNoteId && prev.noteId) updated.set(id, question({id, front:prev.originalFront, back:prev.originalBack}));
        else if (prev.appliedNoteId) updated.delete(id);
      }
      deck = [...updated.values()];
      if (checking) refresh++;
      if (action === 'description' || !job.destination && approve) description = result.description;
      reviewed(result);
      return true;
    } catch (e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not confirm the change. Refresh to check the deck.';
      if (e instanceof ConnectError && e.code === Code.Aborted) reload();
    } finally { saving = false; }
  }

  async function refine(event: SubmitEvent) {
    event.preventDefault();
    if (!canRefine || !model) return;
    refining = true;
    refineError = '';
    try {
      const result = await agentClient.createJob({
        prompt, parentId: job.id, model: model.name, endpoint: model.endpoint,
        reviewVersion: job.reviewVersion, previous: draft.cards,
      });
      request=feedback='';
      void refreshJobs();
      if (onjob) onjob(result.id); else await goto('/agent?job=' + result.id);
    } catch (e) {
      if (e instanceof ConnectError && e.code === Code.Aborted) reload();
      refineError = e instanceof ConnectError ? e.rawMessage : 'Could not start a revision. Check history before retrying.';
    } finally { refining = false; }
  }
</script>

<svelte:window onfocus={() => refresh++} />

{#if sync.warning}<p class="text-sm" role="status">{sync.warning}</p>{/if}
{#if job.cards.length || isActive(job)}
<section class="proposal min-w-0 space-y-3">
  {#if !job.destination}
    <label class="flex items-center gap-3 text-sm font-medium">Deck name
      <input class="input input-sm min-w-0 flex-1" maxlength="140" required bind:value={draft.title} disabled={busy} />
    </label>
  {/if}
  <p class="text-xs text-base-content/70">{job.destination ? 'Approvals save immediately. Reject to undo.' : 'First approval creates the deck. Approvals save immediately.'}</p>
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h3 class="font-semibold"><span class="hidden sm:inline">Proposed cards</span><span class="sm:hidden">Cards</span></h3>
    <div class="flex gap-1 rounded-lg bg-base-200 p-1 text-xs font-medium">
      <button class="rounded-md px-2 py-1 aria-pressed:bg-base-100 aria-pressed:shadow-sm" aria-pressed={pendingOnly} onclick={() => pendingOnly = true}>Pending {pending.length}</button>
      <button class="rounded-md px-2 py-1 aria-pressed:bg-base-100 aria-pressed:shadow-sm" aria-pressed={!pendingOnly} onclick={() => pendingOnly = false}>All {draft.cards.length}</button>
    </div>
  </div>
  {#if pending.length}
    <div class="flex flex-wrap items-center gap-1">
      <button type="button" class="btn btn-soft btn-primary btn-sm gap-1 px-2 text-xs" disabled={busy || checking || unavailable || !clear}
        aria-label="Approve {Math.min(100,clear)} pending" onclick={() => decide('approve')}><Check size={15}/>Approve {Math.min(100,clear)}<span class="max-sm:hidden"> pending</span></button>
      <button type="button" class="btn btn-ghost btn-sm gap-1 px-2 text-xs" disabled={busy}
        aria-label="Reject {Math.min(100,pending.length)} pending" onclick={() => decide('reject')}><X size={15}/>Reject {Math.min(100,pending.length)}<span class="max-sm:hidden"> pending</span></button>
    </div>
    {#if checking}
      <p class="text-xs text-base-content/70" role="status">Checking for similar cards…</p>
    {:else if unavailable}
      <p class="text-xs" role="alert">Couldn’t compare with the deck. <button class="link" onclick={() => refresh++}>Try again</button></p>
    {:else if pending.length > clear}
      <p class="text-xs text-base-content/75" role="status">{pending.length - clear} held for individual review. <button class="link" onclick={async ()=>{
        const i=pending.find(c=>held(c.number-1))!.number-1;
        expanded=i; await tick(); list?.querySelector<HTMLButtonElement>(`[data-card="${i}"]`)?.focus();
      }}>Check first</button></p>
    {/if}
  {/if}
  <div bind:this={list} class="max-h-[clamp(16rem,52dvh,38rem)] divide-y divide-base-300 overflow-y-auto rounded-xl border border-base-300">
    {#each visible as i (i)}
      {const card = $derived(draft.cards[i])}
      {const match = $derived(matches.get(i))}
      {const source = $derived(job.sources[job.cards[i].source-1])}
      <div class={['px-2 sm:px-3', { 'bg-primary/5':job.cards[i].decision === 'approved', 'bg-base-200/60':job.cards[i].decision === 'rejected' }]}>
        <div class="flex items-center gap-1 py-1">
          <button type="button" class="flex min-w-0 flex-1 items-center gap-2 rounded-lg py-1 text-start hover:bg-base-200"
            data-card={i} onkeydown={e => shortcut(e, i)} aria-keyshortcuts="ArrowUp ArrowDown A R E"
            aria-expanded={expanded === i} title="View and edit card {i+1}" onclick={() => expanded = expanded === i ? -1 : i}>
            <span class="w-4 shrink-0 text-center text-xs text-base-content/60 tabular-nums">{i+1}</span>
            <span class="min-w-0 flex-1 text-sm leading-5">
              {#if job.cards[i].reason}<span class="mb-1 block text-xs font-medium text-primary [overflow-wrap:anywhere]">{job.cards[i].reason}</span>{/if}
              <span class="block font-medium [overflow-wrap:anywhere] max-sm:line-clamp-2 sm:truncate" dir="auto">
                {#if !job.cards[i].decision && issues[i]}<span class="mr-1 rounded bg-warning/25 px-1 text-xs">{issues[i]}</span>{/if}
                {#if match}<span class="mr-1 rounded bg-warning/25 px-1 text-xs text-base-content">{match.exact ? 'Same front' : 'Similar'}</span>{/if}
                {#if job.cards[i].noteId}<span class="mr-1 rounded bg-primary/10 px-1 text-xs text-primary">Edit</span>{/if}
                {#if job.cloze}<ClozePrompt text={card.front} active={1} revealed/>{:else}<CardText text={card.front || 'Missing front'}/>{/if}
              </span>
              <span class="block truncate text-left text-base-content/70" dir="auto"><CardText text={card.back || 'Missing back'}/></span>
            </span>
            <ChevronDown size={14} class={expanded === i ? 'rotate-180' : 'opacity-50'}/>
          </button>
          <button type="button" class="btn btn-ghost btn-square btn-sm aria-pressed:bg-success aria-pressed:text-success-content"
            title={job.cards[i].decision === 'approved' ? 'Saved in deck' : 'Approve and save'} aria-label="Approve card {i+1}" aria-pressed={job.cards[i].decision === 'approved'} disabled={busy}
            onclick={() => decide('approve',i)}><Check size={17}/></button>
          <button type="button" class="btn btn-ghost btn-square btn-sm aria-pressed:bg-error aria-pressed:text-error-content"
            title={job.cards[i].decision === 'approved' ? 'Undo this change and reject' : 'Reject'} aria-label="Reject card {i+1}" aria-pressed={job.cards[i].decision === 'rejected'} disabled={busy}
            onclick={() => decide('reject',i)}><X size={17}/></button>
        </div>
        {#if expanded === i}
          <div class="space-y-2 pb-3 text-xs">
            {#if !job.cards[i].decision}
              {#key JSON.stringify([card.front,card.back])}
                <CardCheck id={job.id} number={i+1} {model} {card} disabled={busy} reason={issues[i]}
                  apply={(front,back)=>draft.cards[i]={...card,front,back}}/>
              {/key}
            {/if}
            {#if match}
              <div class="rounded-lg bg-warning/15 p-2 text-sm [overflow-wrap:anywhere]">
                <p class="mb-1 text-xs font-semibold">{match.number ? 'Compare with proposal ' + match.number : 'Similar card in this deck'}</p>
                <p dir="auto"><CardText text={match.front}/></p><p class="text-base-content/75" dir="auto"><CardText text={match.back}/></p>
              </div>
            {/if}
            {#if layout}
              <div class="rounded-xl bg-base-200 p-3 text-center">
                <p class="text-xs opacity-70">{layout.name}</p>
                <TemplateFace {layout} values={{...card.fields,front:card.front,back:card.back}} preview/>
                <hr class="my-2 border-base-300"/>
                <TemplateFace {layout} values={{...card.fields,front:card.front,back:card.back}} preview answer/>
              </div>
            {/if}
            {#if job.cards[i].noteId}
              <div class="grid gap-2 text-sm [overflow-wrap:anywhere] [unicode-bidi:plaintext]" style="grid-template-columns:repeat(auto-fit,minmax(min(100%,14rem),1fr))">
                {#each [['Original',job.cards[i].originalFront,job.cards[i].originalBack],[job.cards[i].decision==='approved' && !edited(i)?'Approved':'Proposed',card.front,card.back]] as [title,front,back], index}
                  <div class={['rounded-lg p-3',index?'bg-primary/10':'bg-base-200']}>
                    <p class="mb-1 text-xs font-semibold">{title}</p>
                    <p dir="auto" class="whitespace-pre-wrap font-medium"><CardText text={front}/></p>
                    <p dir="auto" class="mt-1 whitespace-pre-wrap [unicode-bidi:plaintext]"><CardText text={back}/></p>
                  </div>
                {/each}
              </div>
            {/if}
            <div class="grid gap-2 sm:grid-cols-2">
              <label class="grid gap-1 font-medium">{layout?.fields.find(f=>f.key==='front')?.label||(job.cloze?'Cloze text':'Front')}
                <textarea dir="auto" class="textarea min-h-20 w-full [field-sizing:content]" maxlength="600" bind:value={card.front} disabled={busy}></textarea>
              </label>
              <label class="grid gap-1 font-medium">{layout?.fields.find(f=>f.key==='back')?.label||'Back'}
                <textarea dir="auto" class="textarea min-h-20 w-full [field-sizing:content]" maxlength="2000" bind:value={card.back} disabled={busy}></textarea>
              </label>
            </div>
            {#each layout?.fields.filter(f=>f.key.startsWith('x'))??[] as field}
              <label class="block font-medium">{field.label}
                <textarea class="textarea mt-1 min-h-14 w-full" dir="auto" maxlength="2000" disabled={busy}
                  bind:value={()=>card.fields?.[field.key]||'',value=>card.fields={...card.fields,[field.key]:value}}></textarea>
              </label>
            {/each}
            {#if edited(i)}
              <div class="flex items-center gap-2">
                <button class="btn btn-primary btn-sm" disabled={busy} onclick={() => decide('approve',i)}>{job.cards[i].decision === 'approved' ? 'Save changes' : 'Approve and save'}</button>
                <button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => draft.cards[i] = editable(job.cards[i])}>Reset</button>
              </div>
            {/if}
            {#if job.cloze}
              <div class="rounded-lg bg-base-200 p-3 text-sm"><ClozePrompt text={card.front} active={1}/></div>
            {/if}
            {#if source}
              <div class="space-y-1 rounded-lg bg-base-200 p-2 leading-relaxed [overflow-wrap:anywhere]">
                <p class="font-semibold">Source {job.cards[i].source} · {#if source.url}<a href={source.url} target="_blank" rel="noopener noreferrer" class="link">{source.name || source.url}</a>{:else}{source.name}{/if}</p>
                <p class="max-h-28 overflow-auto whitespace-pre-wrap text-base-content/80" dir="auto">{source.summary}</p>
                {#if source.passage}<details><summary class="cursor-pointer">Original passage</summary><p dir="auto" class="max-h-60 overflow-auto whitespace-pre-wrap [overflow-wrap:anywhere]">{source.passage}</p></details>{/if}
              </div>
            {/if}
          </div>
        {/if}
      </div>
    {/each}
    {#if pendingOnly && !pending.length && draft.cards.length}
      <p class="p-4 text-center text-sm" role="status">All caught up. <button class="link" onclick={() => pendingOnly = false}>View decisions</button></p>
    {/if}
    {#if isActive(job)}
      <p class="flex items-center gap-2 p-3 text-sm text-base-content/70" role="status">
        <span class="loading loading-dots loading-sm"></span>{job.audit ? 'Checking the next batch…' : draft.cards.length ? 'Writing more cards…' : 'Writing the first card…'}
      </p>
    {/if}
  </div>
  <div class="flex flex-wrap justify-between gap-1 text-xs text-base-content/70">
    <span role="status">{saving ? 'Saving…' : approved + ' saved · ' + rejected + ' rejected · ' + (job.cards.length - approved - rejected) + ' pending'}</span>
    {#if sync.status}<span>Draft · {sync.status}</span>{/if}
    {#if storageWarning}<span>Unsaved edits may be lost on refresh.</span>{/if}
  </div>
  {#if visible.length}
    <p class="hidden text-xs text-base-content/65 md:block">Focus a card · ↑ ↓ move · A approve · R reject · E edit</p>
  {/if}
  <details class="text-sm">
    <summary class="cursor-pointer font-medium">
      {job.destination && job.suggestedDescription && job.suggestedDescription !== job.description ? 'Suggested description' : 'Deck description'}
      {#if !job.destination}<span class="text-xs font-normal text-base-content/65"> · Included on creation</span>{/if}
    </summary>
    {#if job.destination && job.description}
      <p class="mt-2 text-xs text-base-content/70 [overflow-wrap:anywhere]">Current · {job.description}</p>
    {/if}
    <textarea class="textarea mt-2 w-full" aria-label="Deck description" dir="auto" maxlength="500" bind:value={description} disabled={busy}></textarea>
    {#if job.destination}
      <button class="btn btn-sm btn-soft mt-1" disabled={busy || description.trim() === job.description} onclick={() => decide('description')}>Update description</button>
    {/if}
  </details>
  {#if error}<p class="text-sm text-error" role="alert">{error}</p>{/if}
</section>
{/if}

<form onsubmit={refine} class="min-w-0 space-y-2">
  {#if rejected}
    <details class="text-sm">
      <summary class="cursor-pointer font-medium">Feedback on rejected cards{feedback.trim() ? ' · Included in follow-up' : ' (optional)'}</summary>
      <textarea class="textarea mt-2 w-full" aria-label="Feedback on rejected cards" placeholder="What should the next draft avoid or change?" maxlength="1000" bind:value={feedback} disabled={busy}></textarea>
    </details>
  {/if}
  {#if prompt.length > 4000}<p class="text-xs text-error" role="alert">Shorten the follow-up or feedback by {prompt.length - 4000} characters.</p>{/if}
  <div class="flex flex-wrap items-end gap-2 rounded-xl border border-base-300 p-2 focus-within:border-primary">
    <textarea class="min-h-12 min-w-0 flex-[1_1_14rem] resize-y p-2 text-sm outline-none" aria-label="Refine proposal" maxlength="4000" bind:value={request}
      disabled={refining || saving} placeholder="Ask for more cards or changes, e.g. add pronunciation to card 2"
      onkeydown={e => { if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) e.currentTarget.form?.requestSubmit(); }}></textarea>
    <button class="btn btn-soft btn-primary btn-sm ml-auto" disabled={!canRefine}>
      {refining ? 'Sending…' : 'Send follow-up'}
    </button>
  </div>
  <p class="text-xs text-base-content/65">{ready ? 'Ask for additions or refer to a card by number. You approve each change.' : 'You can send a follow-up when generation finishes.'}</p>
  {#if refineError}<p class="text-sm text-error" role="alert">{refineError}</p>{/if}
</form>
