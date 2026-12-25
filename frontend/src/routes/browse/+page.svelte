<script lang="ts">
  import CardTutor from '#lib/components/CardTutor.svelte';
  import CardText from '#lib/components/CardText.svelte';
  import { tick, untrack, onMount } from 'svelte';
  import { page } from '$app/state';
  import { timestampDate, timestampFromDate } from '@bufbuild/protobuf/wkt';
  import { ConnectError } from '@connectrpc/connect';
  import type { Note, NoteChange, NoteHit } from '$api/note/v1/note_pb.js';
  import { noteClient } from '#lib/api/client.ts';
  import { activity } from '#lib/agent.svelte.ts';
  import NoteComposer from '#lib/components/NoteComposer.svelte';
  import ClozePrompt from '#lib/components/ClozePrompt.svelte';
  import Search from '@lucide/svelte/icons/search';
  import Filters from '@lucide/svelte/icons/sliders-horizontal';
  import Left from '@lucide/svelte/icons/chevron-left';
  import Right from '@lucide/svelte/icons/chevron-right';
  import Flag from '@lucide/svelte/icons/flag';
  import X from '@lucide/svelte/icons/x';
  import type { PageData } from './$types';

  let { data }: { data:PageData } = $props();
  const filters = [['','All'],['due','Due'],['new','New'],['difficult','Difficult'],['flagged','Flagged'],['duplicates','Duplicates'],['suspended','Suspended'],['trash','Trash']];
  const names = $derived(new Map(data.decks.map(d=>[d.id,d.name])));
  let query = $state('');
  $effect(()=>{query=page.url.searchParams.get('q') ?? '';});
  let deck = $state(untrack(()=>page.url.searchParams.get('deck') ?? ''));
  let filter = $state(untrack(()=>page.url.searchParams.get('filter') ?? ''));
  let advanced = $state(false);
  let kind = $state('');
  let lapses = $state<number>();
  let interval = $state<number>();
  let ease = $state<number>();
  let due = $state('');
  let offset = $state(0);
  let hits = $state.raw<NoteHit[]>([]);
  let total = $state(0);
  let loading = $state(true);
  let saving = $state(false);
  let error = $state('');
  let message = $state('');
  let undo = $state.raw<NoteChange[]>([]);
  let reload = $state(0);
  let selected = $state<string[]>([]);
  let search: HTMLInputElement;
  let editor: HTMLDialogElement;
  let editing = $state(-1);
  let dirty = $state(false);
  let action = $state('');
  let dest = $state('');
  let find = $state('');
  let replacement = $state('');
  let side = $state('front');
  const chosen = $derived(hits.flatMap(h => h.note && selected.includes(h.note.id) ? [h.note] : []));
  const term = $derived(query.trim().toLowerCase());
  const links = $derived(!term ? [] : [
    ...data.decks.filter(d=>d.name.toLowerCase().includes(term)).slice(0,3).map(d=>({label:d.name,href:'/decks/'+d.id,type:'Deck'})),
    ...activity.jobs.filter(j=>j.title.toLowerCase().includes(term)).slice(0,3).map(j=>({label:j.title,href:'/agent?job='+j.id,type:'Agent'}))
  ]);
  const front = (n:Note) => (n.cardTypeId==='cloze' && n.fields.text) || n.fields.front || n.fields.field_1 || n.fields.text || '';
  const back = (n:Note) => n.fields.back || n.fields.field_2 || '';
  const date = (h:NoteHit) => h.dueAt ? timestampDate(h.dueAt).toLocaleDateString(undefined,{month:'short',day:'numeric',year:'numeric'}) : 'Unknown';
  const base = (n:Note) => ({id:n.id,revision:n.revision});
  type Change = Omit<NoteChange,'$typeName'>;
  const replacements = $derived(chosen.flatMap(n=>{
    const value = side==='front' ? front(n) : back(n);
    if (!find || /<(img|audio) /i.test(value)) return [];
    const after = value.replaceAll(find,()=>replacement);
    return value!==after ? [{before:value,after,change:{...base(n),[side]:after}}] : [];
  }));
  function changes():Change[] {
    if (action==='replace') return replacements.map(r=>r.change);
    return chosen.map(n=>{
      const c:Change = base(n);
      if (action==='move') c.deckId=dest;
      if (action==='flag'||action==='unflag') c.flagged=action==='flag';
      if (action==='suspend'||action==='resume') c.suspended=action==='suspend';
      if (action==='trash'||action==='restore') c.trashed=action==='trash';
      return c;
    });
  }

  onMount(()=>{ if (page.url.searchParams.has('focus')) search.focus(); });
  const criteria = $derived.by(()=>{
    const before = due ? new Date(due+'T00:00:00') : null;
    if (before) before.setDate(before.getDate()+1);
    return {query, deckId:deck, filter, kind, minLapses:lapses||0, maxInterval:interval||0, maxEase:ease||0,
      dueBefore:before && Number.isFinite(before.getTime()) ? timestampFromDate(before) : undefined};
  });
  $effect.pre(()=>{ criteria; offset=0; });
  $effect(()=>{
    const request = {...criteria,offset};
    reload;
    const controller = new AbortController();
    loading=true;
    error='';
    selected=[];
    action='';
    const timer=setTimeout(async()=>{
      try {
        const res = await noteClient.browse(request,{signal:controller.signal,timeoutMs:15000});
        if (controller.signal.aborted) return;
        if (request.offset && !res.hits.length) { offset=Math.max(0,request.offset-40);return; }
        hits=res.hits;
        total=res.total;
      } catch {
        if (!controller.signal.aborted) {hits=[]; total=0; error='Could not load notes. Check the filters and retry.';}
      } finally { if (!controller.signal.aborted) loading=false; }
    },request.query ? 180 : 0);
    return ()=>{clearTimeout(timer);controller.abort();};
  });

  async function apply(items:Change[], reverting=false) {
    if (!items.length || saving || loading) return;
    saving=true;
    error='';
    try {
      const result = await noteClient.batch({changes:items});
      undo = reverting ? [] : result.undo;
      message = reverting ? 'Change undone.' : items.length+(items.length===1?' note updated.':' notes updated.');
      if (editor.open) editor.close();
      reload++;
    } catch(e) {
      error = e instanceof ConnectError ? e.rawMessage : 'Could not confirm changes. Refresh before retrying.';
    } finally { saving=false; }
  }

  async function open(i:number) {
    if (!hits[i] || saving || dirty) return;
    editing=i;
    await tick();
    if (!editor.open) editor.showModal();
    editor.querySelector<HTMLElement>('[contenteditable]')?.focus();
  }
  function navigate(e:KeyboardEvent,i:number) {
    if (e.key==='ArrowDown'||e.key==='ArrowUp') {
      e.preventDefault();
      document.getElementById('row-'+(i+(e.key==='ArrowDown'?1:-1)))?.focus();
    }
    if (e.key==='e') { e.preventDefault(); void open(i); }
  }
  function clear(){
    query=deck=filter=kind=due='';
    lapses=interval=ease=undefined;
  }
</script>

<svelte:head><title>Card browser | Orin</title></svelte:head>
<div class="space-y-4">
  <header class="flex flex-wrap items-center justify-between gap-2">
    <h1 class="text-3xl font-semibold tracking-tight">Card browser</h1>
    <span class="text-sm text-base-content/65" role="status">{loading?'Searching…':total.toLocaleString()+(total===1?' note':' notes')}</span>
  </header>
  <div class="surface space-y-3 rounded-2xl p-3 shadow-none sm:p-4">
    <div class="flex flex-wrap items-center gap-2">
      <label class="input min-w-0 flex-[1_1_18rem]"><Search size={17} class="shrink-0 opacity-60"/>
        <input bind:this={search} id="library-search" type="search" class="min-w-0" aria-label="Search library" bind:value={query} maxlength="450" placeholder="Search cards, decks, drafts…"/>
        <kbd class="kbd kbd-sm hidden md:inline-flex">⌘ K</kbd>
      </label>
      <select aria-label="Deck" bind:value={deck} class="select min-w-0 flex-1 sm:max-w-52">
        <option value="">All decks</option>
        {#each data.decks as d}<option value={d.id}>{d.name}</option>{/each}
      </select>
      <button class="btn btn-soft" aria-expanded={advanced} onclick={()=>advanced=!advanced}><Filters size={16}/>Filters{kind||lapses||ease||due||interval?' •':''}</button>
    </div>
    <div class="flex flex-wrap gap-1 max-sm:[&_button]:px-2 max-sm:[&_button]:text-xs">
      {#each filters as [value,label]}
        <button class="btn btn-ghost btn-sm rounded-full font-medium aria-pressed:bg-primary/10 aria-pressed:text-primary" aria-pressed={filter===value} onclick={()=>filter=value}>{label}</button>
      {/each}
    </div>
    {#if advanced}
      <div class="grid grid-cols-2 items-end gap-3 border-t border-base-300 pt-3 text-xs sm:grid-cols-3 lg:grid-cols-6">
        <label>Type<select class="select select-sm mt-1 w-full" bind:value={kind}><option value="">All types</option><option value="basic">Basic</option><option value="cloze">Cloze</option></select></label>
        <label>Due by<input class="input input-sm mt-1 w-full" type="date" bind:value={due}/></label>
        <label>Min lapses<input type="number" step="1" min="0" class="input input-sm mt-1 w-full" bind:value={lapses}/></label>
        <label>Max interval (days)<input type="number" min="0" step="any" class="input input-sm mt-1 w-full" bind:value={interval}/></label>
        <label>Max ease<input type="number" min="0" step="0.1" class="input input-sm mt-1 w-full" bind:value={ease}/></label>
        <button class="btn btn-sm btn-ghost" onclick={clear}>Clear filters</button>
      </div>
    {/if}
  </div>
  {#if links.length}
    <div class="flex flex-wrap gap-2">{#each links as l}
      <a class="btn btn-sm max-w-full" href={l.href}><span class="text-xs opacity-70">{l.type}</span><span class="truncate">{l.label}</span></a>
    {/each}</div>
  {/if}
  {#if filter==='trash'}<p class="text-sm">Restore notes here while their deck exists. Trash is excluded from deck exports and library backups.</p>
  {:else if filter==='duplicates'}<p class="text-sm">Matching fronts across decks, ignoring case, spacing and punctuation. Check answers before deleting.</p>
  {:else if filter==='difficult'}<p class="text-sm">Two or more lapses. Rescue a card with the tutor, or select several to suspend.</p>{/if}
  {#if error}<p class="alert" role="alert">{error}<button class="btn btn-sm" onclick={()=>reload++}>Refresh</button></p>{/if}
  {#if message}<div class="flex items-center justify-between gap-3 rounded-xl bg-primary/10 px-4 py-2 text-sm" role="status">
    {message}
    {#if undo.length}<button class="btn btn-sm btn-ghost" disabled={saving||loading} onclick={()=>apply(undo,true)}>Undo</button>{/if}
    <button class="btn btn-ghost btn-square btn-sm" aria-label="Dismiss" onclick={()=>message=''}><X size={15}/></button>
  </div>{/if}
  {#if selected.length}
    <section class="surface sticky top-2 z-10 max-h-[50dvh] space-y-3 overflow-y-auto rounded-xl p-3 shadow-sm">
      <div class="flex flex-wrap items-center gap-2">
        <strong class="mr-auto text-sm">{selected.length} selected</strong>
        <select class="select select-sm w-40" aria-label="Bulk action" bind:value={action}>
          <option value="">Choose action</option>
          {#if filter==='trash'}<option value="restore">Restore</option>
          {:else}
            <option value="move">Move to deck</option><option value="replace">Find and replace</option>
            <option value="flag">Flag</option><option value="unflag">Remove flag</option>
            <option value="suspend">Suspend</option><option value="resume">Resume</option><option value="trash">Move to trash</option>
          {/if}
        </select>
        {#if action==='move'}<select class="select select-sm w-40" aria-label="Destination" bind:value={dest}>
          <option value="">Choose deck</option>{#each data.decks as d}<option value={d.id}>{d.name}</option>{/each}
        </select>{/if}
        <button class="btn btn-primary btn-sm" disabled={saving||loading||!action||(action==='move'&&!dest)||(action==='replace'&&!replacements.length)} onclick={()=>apply(changes())}>
          {saving?'Saving…':action==='replace'?'Replace '+replacements.length:'Apply'}
        </button>
        <button class="btn btn-ghost btn-sm" disabled={saving} onclick={()=>selected=[]}>Clear</button>
      </div>
      {#if action==='replace'}
        <div class="flex flex-wrap gap-2">
          <select class="select select-sm w-24" aria-label="Side" bind:value={side}><option value="front">Front</option><option value="back">Back</option></select>
          <input class="input input-sm min-w-0 flex-1" placeholder="Find" aria-label="Find" bind:value={find}/>
          <input class="input input-sm min-w-0 flex-1" placeholder="Replace with" aria-label="Replace with" bind:value={replacement}/>
        </div>
        <div class="max-h-32 divide-y divide-base-300 overflow-auto text-sm [overflow-wrap:anywhere]">
          {#if chosen.some(n => /<(img|audio) /i.test(side==='front'?front(n):back(n)))}<p>Fields with media are skipped. Edit these notes individually.</p>{/if}
          {#each replacements as r}<div class="grid grid-cols-2 gap-3 py-1"><del dir="auto">{r.before}</del><span dir="auto">{r.after}</span></div>{/each}
        </div>
      {/if}
    </section>
  {/if}
  {#if loading && !hits.length}<div class="grid min-h-32 place-items-center"><span class="loading loading-spinner"></span></div>
  {:else if hits.length}
    <section inert={loading||saving} class="surface divide-y divide-base-300 overflow-hidden rounded-2xl shadow-none inert:opacity-50">
      <div class="flex items-center gap-3 bg-base-200/50 px-4 py-3 text-xs font-medium text-base-content/70">
        <input type="checkbox" class="checkbox checkbox-sm" aria-label="Select page" checked={selected.length===hits.length} indeterminate={selected.length>0&&selected.length<hits.length} onchange={e=>selected=e.currentTarget.checked?hits.map(h=>h.note!.id):[]}/>
        <span class="flex-1">Select page</span><span class="hidden sm:inline">↑ ↓ navigate · Enter to edit</span>
      </div>
      {#each hits as h,i (h.note!.id)}
        {const n = $derived(h.note!)}
        <div class="flex items-center gap-3 px-4 hover:bg-base-200/60">
          <input type="checkbox" class="checkbox checkbox-sm" aria-label="Select note {i+1}" bind:group={selected} value={n.id}/>
          <button id="row-{i}" class="grid min-w-0 flex-1 gap-1 py-3 text-left text-sm sm:grid-cols-[1fr_1fr_9rem] sm:items-center sm:gap-4"
            onclick={()=>open(i)} onkeydown={e=>navigate(e,i)}>
            <span class="min-w-0">
              <span class="mb-1 flex items-center gap-1.5 text-xs text-base-content/65">
                {#if n.flagged}<Flag size={13} class="shrink-0 text-primary"/>{/if}
                <span class="truncate">{names.get(n.deckId)}</span>
                {#if h.cards>1}<span class="shrink-0">{h.cards} cards</span>{/if}
                {#if h.copies>1}<span class="shrink-0 rounded bg-warning/25 px-1 text-base-content">{h.copies} matches</span>{/if}
              </span>
              <span class="line-clamp-2 font-semibold [overflow-wrap:anywhere]" dir="auto">{#if n.cardTypeId==='cloze'}<ClozePrompt text={front(n)} revealed/>{:else}<CardText text={front(n)}/>{/if}</span>
            </span>
            <span class="line-clamp-2 text-base-content/75 [overflow-wrap:anywhere]" dir="auto"><CardText text={back(n)}/></span>
            <span class="flex flex-wrap gap-2 text-xs text-base-content/70 sm:flex-col sm:gap-1 sm:text-right">
              <span class={h.due?'font-semibold text-primary':''}>{n.trashed?'In trash':n.suspended?'Suspended':h.due?(h.isNew?'New · due':'Due now'):date(h)}</span>
              {#if h.lapses}<span>{h.lapses} {h.lapses===1?'lapse':'lapses'}</span>{/if}
            </span>
          </button>
          {#if filter==='difficult'}
            <CardTutor card={{id:h.hardestCardId,fields:n.fields,cardType:n.cardTypeId}} lapses={h.lapses} onedit={()=>{undo=[];reload++}}/>
          {/if}
        </div>
      {/each}
    </section>
    <div class="flex items-center justify-between gap-2 text-sm">
      <button class="btn btn-sm" disabled={loading||!offset} onclick={()=>{offset-=40;window.scrollTo(0,0)}}><Left size={15}/>Previous</button>
      <span>{offset+1}–{offset+hits.length} of {total}</span>
      <button class="btn btn-sm" disabled={loading||offset+hits.length>=total} onclick={()=>{offset+=40;window.scrollTo(0,0)}}>Next<Right size={15}/></button>
    </div>
  {:else if !error}
    <div class="surface rounded-2xl p-8 text-center shadow-none">No matching notes. <button class="link" onclick={clear}>Clear filters</button></div>
  {/if}
</div>

<dialog bind:this={editor} class="modal justify-items-end" aria-label="Note details" onclose={()=>{editing=-1;dirty=false;}} oncancel={e=>saving&&e.preventDefault()}>
  {#if hits[editing]}
    {const h = $derived(hits[editing])}
    {const n = $derived(h.note!)}
    <div class="modal-box flex h-dvh max-h-dvh w-full max-w-xl flex-col gap-5 rounded-none p-5 sm:p-7">
      <div class="flex items-center gap-1">
        <h2 class="mr-auto text-lg font-semibold">{n.trashed?'Deleted note':'Edit note'}</h2>
        <button class="btn btn-sm btn-ghost btn-square" disabled={dirty||saving||!editing} onclick={()=>open(editing-1)} aria-label="Previous note"><Left size={17}/></button>
        <button class="btn btn-sm btn-ghost btn-square" disabled={dirty||saving||editing===hits.length-1} onclick={()=>open(editing+1)} aria-label="Next note"><Right size={17}/></button>
        <button class="btn btn-ghost btn-square btn-sm" disabled={saving} aria-label="Close" onclick={()=>editor.close()}><X size={18}/></button>
      </div>
      <div class="rounded-xl bg-base-200 p-4 text-sm">
        <p class="truncate font-semibold">{names.get(n.deckId)} · {n.cardTypeId}</p>
        <p class="mt-1 text-base-content/75">Due {date(h)} · {h.intervalDays.toFixed(1)} days · Ease {h.ease.toFixed(2)} · {h.lapses} lapses</p>
        {#if h.cards>1}<p class="mt-1 text-xs">{h.cards} sibling cards. Earliest due date, shortest interval, lowest ease and highest lapse count shown.</p>{/if}
      </div>
      {#if error}<p role="alert" class="text-sm text-error">{error}</p>{/if}
      {#if n.trashed}
        <p dir="auto"><CardText text={front(n)}/></p><p dir="auto"><CardText text={back(n)}/></p>
        <button class="btn btn-primary" disabled={saving} onclick={()=>apply([{...base(n),trashed:false}])}>Restore note</button>
      {:else}
        {#if n.cardTypeId==='cloze'}<p class="text-xs">Keep the same blank numbers here. Open the deck to add or remove blanks.</p>{/if}
        {#key n.id}
          <div oninput={()=>dirty=true}>
            <NoteComposer edit={{front:front(n),back:back(n),cloze:n.cardTypeId==='cloze'}} adding={saving} oncancel={()=>editor.close()}
              onsubmit={async(_,a,b)=>{await apply([{...base(n),front:a,...(b!==back(n)?{back:b}:{})}]);}}/>
          </div>
        {/key}
        <div class="flex flex-wrap gap-2">
          <button class="btn btn-sm btn-soft" disabled={saving||dirty} onclick={()=>apply([{...base(n),flagged:!n.flagged}])}>{n.flagged?'Remove flag':'Flag'}</button>
          <button class="btn btn-sm btn-soft" disabled={saving||dirty} onclick={()=>apply([{...base(n),suspended:!n.suspended}])}>{n.suspended?'Resume':'Suspend'}</button>
          <button class="btn btn-ghost btn-sm text-error" disabled={saving||dirty} onclick={()=>apply([{...base(n),trashed:true}])}>Move to trash</button>
        </div>
      {/if}
    </div>
  {/if}
</dialog>
