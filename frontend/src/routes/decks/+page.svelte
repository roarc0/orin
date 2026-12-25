<script lang="ts">
  import { tick, untrack } from 'svelte';
  import { goto, invalidateAll, replaceState } from '$app/navigation';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import Inbox from '@lucide/svelte/icons/inbox';
  import Topics from './Topics.svelte';
  import Plus from '@lucide/svelte/icons/plus';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { deckClient } from '#lib/api/client.ts';
  import { activity, inbox, isActive, pendingCount } from '#lib/agent.svelte.ts';
  import Landscape from '#lib/components/Landscape.svelte';
  import Today from '#lib/components/Today.svelte';
  import {topics,topicColor} from '#lib/library.ts';
  import Grid from '@lucide/svelte/icons/layout-grid';
  import List from '@lucide/svelte/icons/list';
  import { page } from '$app/state';
  import DeckCard from '#lib/components/DeckCard.svelte';
  import TransferPanel from '#lib/components/TransferPanel.svelte';
  import { deckColors, deckIcons, deckTint } from '#lib/deckAppearance.ts';
  import type { PageData } from './$types';

  let { data }: { data: PageData } = $props();
  let dialog: HTMLDialogElement;
  let mode = $state<'create' | 'edit'>('create');
  let target = $state<Deck | null>(null);
  let saving = $state(false);
  let error = $state('');
  let name = $state('');
  let description = $state('');
  let color = $state('');
  let icon = $state('');
  let topicText = $state('');
  let limit = $state<number>();
  let query = $state(untrack(()=>page.url.searchParams.get('q') ?? ''));
  let sort = $state(untrack(()=>page.url.searchParams.get('sort') ?? 'due'));
  let archived = $state(false);
  let topic = $state('');
  let colors=$state<Record<string,string>>({});
  const selected=$derived(topics(topic));
  function toggle(t:string){
    topic=(selected.includes(t)?selected.filter(v=>v!==t):[...selected,t]).join(', ');
  }
  let undo=$state.raw<{message:string;deck:Deck;trash:boolean}>();
  $effect(()=>{
    if(undo){const timer=setTimeout(()=>undo=undefined,10000);return ()=>clearTimeout(timer)}
  });
  async function trash(deck:Deck,restore=false){
    saving=true;
    actionError='';
    try{
      if(restore) await deckClient.restoreDeck({id:deck.id});
      else await deckClient.deleteDeck({id:deck.id});
      undo=restore?undefined:{message:deck.name+' moved to trash',deck,trash:true};
      topic='';
      await invalidateAll();
    }catch{actionError='Could not confirm changes. Refresh your library.'}
    finally{saving=false}
  }
  async function revert(){
    if(!undo) return;
    if(undo.trash){await trash(undo.deck,true);return}
    const current=data.decks.find(d=>d.id===undo?.deck.id);
    if(current && current.archived!==undo.deck.archived) await organize(current,'archive',true);
  }
  let grouped = $state(false);
  const preference = $derived('orin:list:'+data.user!.id);
  let compact = $state(untrack(()=>{try{return localStorage.getItem(preference)==='true'}catch{return false}}));
  let actionError = $state('');
  const active = $derived(data.decks.filter(d=>!d.archived));
  const decks = $derived(data.decks.filter(d=>d.archived===archived).sort((a,b) =>
    Number(b.pinned)-Number(a.pinned) || (sort==='name'?0:sort==='recent'?Number(b.lastStudied-a.lastStudied):b.dueCount-a.dueCount) || a.name.localeCompare(b.name)));
  const allTopics = $derived([...new Set(decks.flatMap(d=>topics(d.topics)))].sort());
  const visible = $derived(decks.filter(d => (!topic || topics(d.topics).some(t=>selected.includes(t))) && (d.name+' '+d.topics).toLowerCase().includes(query.trim().toLowerCase())));
  const groups = $derived(grouped && !topic && allTopics.length ? [...allTopics,''].map(t=>({title:t,items:visible.filter(d=>t?topics(d.topics).includes(t):!d.topics)})).filter(g=>g.items.length) : [{title:'',items:visible}]);

  function remember(){
    const url=new URL(page.url.href);
    if(query) url.searchParams.set('q',query); else url.searchParams.delete('q');
    if(sort!=='due') url.searchParams.set('sort',sort); else url.searchParams.delete('sort');
    if(url.href!==page.url.href) replaceState(url,page.state);
  }
  $effect(()=>{query;sort;untrack(remember)});

  function view(value:boolean){
    compact=value;
    try{localStorage.setItem(preference,String(value))}catch{}
  }
  async function organize(deck:Deck, action:'pin'|'archive'|'copy',reverting=false){
    actionError='';
    saving=true;
    try {
      if(action==='copy'){
        await deckClient.createDeck({name:deck.name+' (copy)',copyFrom:deck.id});
        archived=false; topic=query='';
      } else {
        await deckClient.updateDeck({id:deck.id,name:deck.name,description:deck.description,
          ...(action==='pin'?{pinned:!deck.pinned}:{archived:!deck.archived})});
        if(action==='archive') undo=reverting?undefined:{message:deck.name+(deck.archived?' restored':' archived'),deck,trash:false};
        topic='';
      }
      await invalidateAll();
    } catch { actionError='Could not update your library. Please try again.'; }
    finally {saving=false;}
  }
  const cards = $derived(decks.reduce((sum, d) => sum + d.cardCount, 0));
  const draft = $derived(activity.jobs.find(isActive));
  const pending = $derived(pendingCount(inbox()));
  const title = $derived({ create: 'Add deck', edit: 'Rename and style' }[mode]);

  $effect(()=>{
    if (page.url.searchParams.get('create')!=='1') return;
    const url=new URL(page.url.href);
    url.searchParams.delete('create');
    replaceState(url,page.state);
    void open('create');
  });

  async function open(next: typeof mode, deck: Deck | null = null) {
    mode = next;
    target = deck;
    name = deck?.name ?? '';
    description = deck?.description ?? '';
    color = deck?.color ?? '';
    icon = deck?.icon ?? '';
    topicText = deck?.topics ?? '';
    limit = deck && deck.newLimit>=0 ? deck.newLimit : undefined;
    error = '';
    await tick();
    dialog.showModal();
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving || !name.trim()) return;
    const options={topics:topics(topicText).join(', '),newLimit:limit??-1,zone:Intl.DateTimeFormat().resolvedOptions().timeZone||'UTC'};
    saving = true;
    try {
      if (mode === 'edit') {
        topic='';
        await deckClient.updateDeck({ id: target!.id, name: name.trim(), description: description.trim(), color, icon, ...options });
        dialog.close();
        await invalidateAll();
      } else {
        const { deck } = await deckClient.createDeck({ name: name.trim(), description: description.trim(), color, icon, ...options });
        dialog.close();
        await goto('/decks/' + deck!.id);
      }
    } catch {
      error = 'Could not save your changes. Check your connection and try again.';
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head><title>Decks | Orin</title></svelte:head>

{#if active.some(d=>d.cardCount)}
  <Today decks={active} owner={data.user!.id}/>
{:else}
  <section class="hero-panel relative isolate overflow-hidden rounded-2xl border border-base-300 p-6 sm:p-9">
    <Landscape/>
    <h1 class="text-3xl font-semibold tracking-tight">What will you learn?</h1>
    <div class="mt-5 flex flex-wrap gap-2">
      {#if active.length}<a class="btn btn-primary" href="/decks/{active[0].id}">Add first note</a>
      {:else}<button class="btn btn-primary" onclick={()=>open('create')}><Plus size={17}/> Create a deck</button>{/if}
      <a class="btn btn-ghost" href="/transfer">Import a deck</a>
      <a class="btn btn-ghost" href="/agent"><Sparkles size={16}/> Build with AI</a>
    </div>
  </section>
{/if}

{#if pending}
  <a class="surface mt-4 flex items-center gap-3 rounded-xl px-4 py-3 text-sm shadow-none hover:border-primary/50" href="/agent?inbox=all">
    <Inbox size={18} class="shrink-0 text-primary" />
    <span class="flex-1 font-semibold">Agent inbox</span>
    {#if draft}<span class="hidden text-base-content/65 sm:inline">Generating more cards…</span>{/if}
    <span class="font-medium text-primary">{pending} pending</span>
    <ArrowRight size={16} class="shrink-0 text-primary" />
  </a>
{:else if draft}
  <a class="surface mt-4 flex items-center gap-3 rounded-xl px-4 py-3 text-sm shadow-none hover:border-primary/50" href="/agent?job={draft.id}">
    <Sparkles size={17} class="shrink-0 text-primary" />
    <div class="min-w-0 flex-1">
      <p class="truncate font-semibold">{draft.title}</p>
      <p class="truncate text-base-content/65">{draft.step} · {draft.completed} of {draft.total} steps</p>
    </div>
    <span class="font-medium text-primary">View progress</span>
    <ArrowRight size={16} class="shrink-0 text-primary" />
  </a>
{/if}

{#if data.decks.length}
  <section class="mt-5 sm:mt-8">
    <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-xl font-semibold tracking-tight">{archived?"Archived decks":"Your decks"}</h2>
        <p class="text-sm text-base-content/65">{decks.length} {decks.length === 1 ? 'deck' : 'decks'} · {cards} {cards === 1 ? 'card' : 'cards'}</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <a class="btn btn-ghost" href="/agent"><Sparkles size={16} class="text-primary" /> Build with AI</a>
        <button class="btn border-base-300 bg-base-100 shadow-none" onclick={() => open('create')}><Plus size={17} /> Add deck</button>
        <TransferPanel compact />
      </div>
    </div>
    <div class="mb-4 flex flex-wrap items-center gap-2">
      <input type="search" class="input input-sm min-w-32 max-sm:w-full sm:flex-1" aria-label="Search decks" placeholder="Search decks and topics" bind:value={query}/>
      <select class="select select-sm w-36 max-sm:flex-1" aria-label="Sort decks" bind:value={sort}>
        <option value="due">Most due</option><option value="name">Name</option><option value="recent">Last studied</option>
      </select>
      <div class="join">
        <button class="btn btn-sm join-item aria-pressed:bg-primary/15" aria-pressed={!compact} aria-label="Grid view" onclick={()=>view(false)}><Grid size={15}/></button>
        <button class="btn btn-sm join-item aria-pressed:bg-primary/15" aria-pressed={compact} aria-label="List view" onclick={()=>view(true)}><List size={15}/></button>
      </div>
      <Topics decks={data.decks} bind:colors bind:topic bind:query bind:sort bind:archived/>
      {#if archived || active.length!==data.decks.length}
        <button class="btn btn-sm btn-ghost aria-pressed:bg-primary/10" aria-pressed={archived} onclick={()=>{archived=!archived; topic=query=''}}>{archived?'Back to active':'Archived · '+(data.decks.length-active.length)}</button>
      {/if}
    </div>
    {#if allTopics.length}
      <div class="mb-4 flex flex-wrap items-center gap-2">
        {#each allTopics as t}
          <button class="btn btn-sm rounded-full border-base-300 bg-base-100 text-xs aria-pressed:bg-primary/15" aria-pressed={selected.includes(t)} onclick={()=>toggle(t)}>
            <span class="size-2 rounded-full" style:background={topicColor(t,colors)}></span>{t}
          </button>
        {/each}
        {#if topic}
          <button class="btn btn-xs btn-ghost" onclick={()=>topic=''}>Clear</button>
          {#if !archived && topic.length<=500}<a class="btn btn-sm btn-soft btn-primary" href={'/review?session=custom&cards=10&topic='+encodeURIComponent(topic)}>Study selected topics</a>{/if}
        {/if}
        {#if !topic}<label class="ml-auto flex items-center gap-2 text-sm"><input type="checkbox" class="checkbox checkbox-sm" bind:checked={grouped}/>Group by topic</label>{/if}
      </div>
    {/if}

    {#snippet tiles(items:Deck[])}
      <div class={compact?'grid gap-2':'grid gap-4 sm:grid-cols-2 lg:grid-cols-3'}>
        {#each items as deck (deck.id)}
          <DeckCard {colors} {deck} {compact} {saving} {organize} onedit={(d) => open('edit', d)} ondelete={d=>trash(d)} />
        {/each}
      </div>
    {/snippet}
    {#if !visible.length}<p>No matching decks.</p>{/if}
    {#each groups as group (group.title)}
      {#if grouped && !topic && allTopics.length}
        <details open class="mb-4"><summary class="mb-3 cursor-pointer font-semibold">{group.title||'Untagged'} · {group.items.length}</summary>{@render tiles(group.items)}</details>
      {:else}{@render tiles(group.items)}{/if}
    {/each}
  </section>
{/if}

{#if actionError}<p role="alert" class="my-4 text-error">{actionError}</p>{/if}
{#if data.trash.length}
  <details class="surface mt-5 rounded-xl p-4 text-sm">
    <summary class="cursor-pointer font-semibold">Trash · {data.trash.length}</summary>
    {#each data.trash as removed}
      <div class="mt-2 flex items-center justify-between gap-3"><span class="truncate">{removed.name}</span>
        <button class="btn btn-sm btn-soft" disabled={saving} onclick={()=>trash(removed,true)}>Restore deck</button>
      </div>
    {/each}
  </details>
{/if}
{#if undo}
  <div role="status" class="fixed inset-x-4 bottom-24 z-40 mx-auto flex max-w-md items-center gap-3 rounded-xl bg-neutral p-3 text-sm text-neutral-content shadow-lg md:bottom-6">
    <span class="flex-1 truncate">{undo.message}</span>
    <button class="btn btn-sm" disabled={saving} onclick={revert}>Undo</button>
    <button aria-label="Dismiss" class="btn btn-sm btn-ghost" onclick={()=>undo=undefined}>×</button>
  </div>
{/if}

<dialog class="modal" bind:this={dialog} aria-labelledby="dialog-title" oncancel={(e) => saving && e.preventDefault()}>
  <form class="modal-box space-y-5" onsubmit={save}>
    <h2 id="dialog-title" class="text-xl font-semibold">{title}</h2>
      <label class="grid gap-2 text-sm font-medium">Name
        <input id="deck-name" class="input w-full" placeholder="Italian vocabulary" bind:value={name} required />
      </label>
      <label class="grid gap-2 text-sm font-medium">Description (optional)
        <textarea id="deck-description" class="textarea w-full" placeholder="What are you studying?" bind:value={description}></textarea>
      </label>
      <div class="grid gap-3 sm:grid-cols-[1fr_9rem]">
        <label class="grid gap-1 text-sm font-medium">Topics
          <input class="input w-full" placeholder="Languages, Travel" maxlength="160" bind:value={topicText}/>
          <span class="text-xs font-normal text-base-content/65">Separate with commas</span>
        </label>
        <label class="grid gap-1 text-sm font-medium">New cards / day
          <input class="input w-full" placeholder="Unlimited" type="number" min="0" max="9999" bind:value={limit}/>
          <span class="text-xs font-normal text-base-content/65">0 pauses new cards</span>
        </label>
      </div>
      <fieldset class="grid gap-2">
        <legend class="mb-2 text-sm font-medium">Color</legend>
        <div class="flex flex-wrap gap-2">
          {#each deckColors as c (c)}
            <label class="swatch" style={c ? `--swatch: var(--color-${c})` : ''} title={c || 'Default'}>
              <input class="sr-only" type="radio" name="color" value={c} bind:group={color} aria-label={c || 'Default color'} />
            </label>
          {/each}
        </div>
      </fieldset>
      <fieldset class="grid gap-2">
        <legend class="mb-2 text-sm font-medium">Icon</legend>
        <div class="grid grid-cols-6 gap-1.5 sm:grid-cols-9">
          {#each Object.entries(deckIcons) as [key, Icon] (key)}
            <label class="icon-option grid aspect-square place-items-center rounded-lg border border-transparent text-base-content/70"
              style={icon === key || (!icon && key === 'layers') ? deckTint(color || 'primary') : ''} title={key}>
              <input class="sr-only" type="radio" name="icon" value={key === 'layers' ? '' : key} bind:group={icon} aria-label={key} />
              <Icon size={18} />
            </label>
          {/each}
        </div>
      </fieldset>
    {#if error}<p role="alert" class="text-error">{error}</p>{/if}
    <div class="flex justify-end gap-2">
      <button class="btn btn-ghost" type="button" disabled={saving} onclick={() => dialog.close()}>Cancel</button>
      <button class="btn btn-primary" disabled={saving || !name.trim()}>
        {{ create: 'Create deck', edit: 'Save' }[mode]}
      </button>
    </div>
  </form>
</dialog>

<style>
  .swatch {
    --swatch: var(--color-base-content);
    width: 1.75rem;
    height: 1.75rem;
    border-radius: 9999px;
    cursor: pointer;
    background: color-mix(in oklch, var(--swatch) 70%, var(--color-base-100));
    outline-offset: 2px;
  }
  .swatch:has(:checked) {
    outline: 2px solid var(--swatch);
  }
  .swatch:has(:focus-visible), .icon-option:has(:focus-visible) {
    outline: 2px solid var(--color-primary);
  }
  .icon-option {
    cursor: pointer;
  }
  .icon-option:hover {
    background: var(--color-base-200);
  }
  .hero-panel {
    background: linear-gradient(105deg, var(--color-base-100) 20%, color-mix(in oklch, var(--color-primary) 10%, var(--color-base-100)));
  }
</style>
