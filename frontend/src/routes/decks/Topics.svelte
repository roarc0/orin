<script lang="ts">
  import {onMount} from 'svelte';
  import {invalidateAll} from '$app/navigation';
  import type {Deck} from '$api/deck/v1/deck_pb.js';
  import {deckClient} from '#lib/api/client.ts';
  import {Progress} from '#lib/progress.svelte.ts';
  import {topics} from '#lib/library.ts';
  import Tags from '@lucide/svelte/icons/tags';

  type Filter={topic:string;query:string;sort:string;archived:boolean};
  let {decks,colors=$bindable(),topic=$bindable(),query=$bindable(),sort=$bindable(),archived=$bindable()}:{
    decks:Deck[];colors:Record<string,string>;topic:string;query:string;sort:string;archived:boolean;
  }=$props();
  const sync=new Progress('library');
  let saved=$state<Filter[]>([]);
  let loaded=$state(false);
  let dialog:HTMLDialogElement;
  let current=$state('');
  let name=$state('');
  let color=$state('#3975ce');
  let selection=$state<string[]>([]);
  let error=$state('');
  let busy=$state(false);
  const names=$derived([...new Set(decks.flatMap(d=>topics(d.topics)))].sort());
  const filter=$derived({topic,query,sort,archived});
  const exists=$derived(saved.some(f=>f.query===query && f.topic===topic && f.archived===archived && f.sort===sort));
  onMount(()=>{
    void sync.load().then(payload=>{
      const prefs=JSON.parse(payload||'{}');
      if(Array.isArray(prefs.saved)) saved=prefs.saved.filter((f:Filter)=>f && typeof f.topic==='string' && typeof f.query==='string' && typeof f.archived==='boolean' && ['name','recent','due'].includes(f.sort));
      colors=Object.fromEntries(Object.entries<string>(prefs.colors??{}).filter(([,v])=>typeof v==='string' && /^#[a-f0-9]{6}$/i.test(v)));
      loaded=true;
    });
  });
  function persist(){sync.save(JSON.stringify({colors,saved}),0)}
  function choose(value:string){
    error='';
    current=name=value;
    color=Object.hasOwn(colors,value)?colors[value]:'#3975ce';
    selection=decks.filter(d=>topics(d.topics).includes(value)).map(d=>d.id);
  }
  function apply(f:Filter){topic=f.topic;query=f.query;sort=f.sort;archived=f.archived}
  function rename(text:string){
    return [...new Set(topics(text).map(t=>t===current?name.trim():t))].join(', ');
  }
  async function save(){
    const next=name.trim();
    if(!next || next.includes(',') || busy) return;
    if(current!==next && names.includes(next)){error='Choose the existing topic above to edit its decks.';return}
    const changes=decks.flatMap(d=>{
      const before=topics(d.topics);
      const include=selection.includes(d.id);
      if(!include && !before.includes(current)) return [];
      const after=before.filter(t=>t!==current);
      if(include) after.push(next);
      if(include && next===current && before.includes(next)) return [];
      return [{id:d.id,before:d.topics,after:after.join(', ')}];
    });
    busy=true;error='';
    try{
      if(changes.length) await deckClient.setTopics({changes});
      if(current){
        topic=rename(topic);
        saved=saved.map(f=>({...f,topic:rename(f.topic)}));
        delete colors[current];
      }
      colors={...colors,[next]:color};
      persist();
      await invalidateAll();
      dialog.close();
    }catch{error='Could not confirm changes. Refresh the library and check the topic limits.'}
    finally{busy=false}
  }
</script>

<button class="btn btn-soft btn-sm" disabled={!loaded} onclick={()=>{choose(topics(topic)[0]??'');dialog.showModal()}}><Tags size={15}/>Topics</button>
{#if loaded && (query||topic) && !exists && saved.length<20}
  <button class="btn btn-sm btn-ghost" onclick={()=>{saved.push({...filter});persist()}}>Save filter</button>
{/if}
{#if saved.length}
  <div class="flex w-full flex-wrap items-center gap-2 text-xs">
    <strong>Saved</strong>
    {#each saved as f,i}
      {const label=$derived([f.archived?'Archived':'', f.query, f.topic].filter(Boolean).join(' · '))}
      <div class="join">
        <button class="btn btn-xs join-item max-w-56" onclick={()=>apply(f)}><span class="truncate">{label}</span></button>
        <button class="btn btn-xs join-item" aria-label="Remove filter {label}" onclick={()=>{saved.splice(i,1);persist()}}>×</button>
      </div>
    {/each}
  </div>
{/if}
{#if sync.warning}<p class="text-sm" role="alert">{sync.warning}</p>{/if}
<dialog class="modal" bind:this={dialog} aria-label="Manage topics" oncancel={e=>busy&&e.preventDefault()}>
  <form class="modal-box space-y-4" onsubmit={e=>{e.preventDefault();void save()}}>
    <h2 class="text-xl font-semibold">Manage topics</h2>
    <fieldset class="space-y-4" disabled={busy}>
      <select aria-label="Choose topic" class="select w-full" value={current} onchange={e=>choose(e.currentTarget.value)}>
        <option value="">New topic</option>
        {#each names as t}<option value={t}>{t}</option>{/each}
      </select>
      <div class="flex items-center gap-3">
        <input aria-label="Topic color" type="color" class="size-10 cursor-pointer rounded" bind:value={color}/>
        <input class="input flex-1" aria-label="Topic name" placeholder="Topic name" maxlength="80" bind:value={name} required/>
      </div>
      <p class="text-sm">Assign to decks · {selection.length} selected</p>
      <div class="max-h-60 divide-y divide-base-300 overflow-y-auto">
        {#each decks as d (d.id)}
          <label class="flex items-center gap-3 py-2 text-sm"><input type="checkbox" class="checkbox checkbox-sm" bind:group={selection} value={d.id}/>{d.name}{d.archived?' · Archived':''}</label>
        {/each}
      </div>
      {#if error}<p role="alert" class="text-sm text-error">{error}</p>{/if}
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-ghost" onclick={()=>dialog.close()}>Cancel</button>
        <button disabled={!selection.length||!name.trim()||name.includes(',')} class="btn btn-primary">Save topic</button>
      </div>
    </fieldset>
  </form>
</dialog>
