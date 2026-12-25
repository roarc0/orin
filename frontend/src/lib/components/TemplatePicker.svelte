<script lang="ts">
  import {onMount} from 'svelte';
  import {userClient} from '#lib/api/client.ts';
  import {layoutOf,library,preset,presets,validLayout,directions,type Layout} from '#lib/templates.ts';
  import TemplateFace from './TemplateFace.svelte';
  import Grip from '@lucide/svelte/icons/grip-vertical';
  let {raw=$bindable(''),values={},disabled=false,editing=false,designer=true,options=[]}:{
    raw:string;values?:Record<string,string>;disabled?:boolean;editing?:boolean;designer?:boolean;options?:string[]
  }=$props();
  let items=$state<Layout[]>([]),revision=$state(-1);
  let draft=$state<Layout>(preset('New template','Question','Answer'));
  let panel=$state<HTMLDialogElement>()!;
  let phone=$state(false),busy=$state(false),error=$state(''),drag=-1;
  let direction=$state('front');
  const current=$derived(layoutOf(raw));
  const all=$derived([...items,...options.flatMap(o=>layoutOf(o)??[]),...presets].filter((v,i,a)=>a.findIndex(x=>x.name===v.name)===i));
  const valid=$derived(validLayout(draft));
  onMount(()=>{void userClient.syncProgress({slot:'templates'}).then(r=>{revision=r.revision;items=library(r.payload)}).catch(()=>error='Saved templates unavailable. Reload to reconnect.')});
  function open(){
    draft=current??preset('New template','Question','Answer');
    direction='front';
    panel.showModal();
  }
  function move(i:number,to:number){
    if(i<0||to<0||to>=draft.fields.length)return;
    const [field]=draft.fields.splice(i,1);
    draft.fields.splice(to,0,field);
  }
  function add(){
    let i=2;
    while(draft.fields.some(f=>f.key==='x'+i) || values['x'+i])i++;
    draft.fields.push({key:'x'+i,label:'Field '+(draft.fields.length+1),size:17});
  }
  async function save(){
    if(!valid || busy)return;
    busy=true;
    const next=[draft,...items.filter(l=>l.name!==draft.name)];
    try{
      const res=await userClient.syncProgress({slot:'templates',payload:JSON.stringify({items:next}),revision});
      items=next;revision=res.revision;raw=JSON.stringify(draft);error='';panel.close();
    }catch{error='Could not save this template. Check your connection or reload if it changed elsewhere.'}
    finally{busy=false}
  }
</script>

<div class="flex flex-wrap items-center gap-2">
  <select aria-label="Note template" class="select select-sm w-auto max-w-full" value={raw} disabled={disabled||editing}
    onchange={e=>raw=e.currentTarget.value}>
    <option value="">Basic</option>
    {#if current && !all.some(l=>JSON.stringify(l)===raw)}<option value={raw}>{current.name} · current</option>{/if}
    {#each all as l}<option value={JSON.stringify(l)}>{l.name}</option>{/each}
  </select>
  {#if designer}
    <button class="btn btn-ghost btn-sm text-primary" type="button" disabled={disabled} onclick={open}>{current?'Customize':'Design template'}</button>
    {#if current}<span class="text-xs opacity-70">{directions(current).length} per note</span>{/if}
  {/if}
  {#if error}<span role="alert" class="text-xs text-error">{error}</span>{/if}
</div>
{#if designer}
<dialog class="modal" bind:this={panel} onkeydown={e=>{if(e.key==="Enter" && e.target instanceof HTMLInputElement)e.preventDefault()}} aria-label="Design template" oncancel={e=>busy&&e.preventDefault()}>
  <div class="modal-box max-w-5xl space-y-4 max-sm:p-4">
    <div class="flex items-center justify-between"><h2 class="text-xl font-semibold">Design template</h2><button class="btn btn-ghost btn-sm" type="button" onclick={()=>panel.close()} disabled={busy}>Cancel</button></div>
    <div class="grid gap-5 lg:grid-cols-[1.3fr_1fr]">
      <fieldset disabled={busy} class="min-w-0 space-y-3">
        <input aria-label="Template name" class="input w-full font-medium" maxlength="40" bind:value={draft.name}/>
        <p class="text-xs opacity-70">Drag fields or use the arrows. The first question and answer fields define the study directions.</p>
        {#each draft.fields as f,i (f.key)}
          <div class="space-y-2 rounded-xl border border-base-300 p-2" role="group" aria-label={'Field '+(i+1)}
            ondragover={e=>e.preventDefault()} ondrop={e=>{e.preventDefault();move(drag,i);drag=-1}}>
            <div class="flex flex-wrap items-center gap-1">
              <button type="button" class="cursor-grab" draggable="true" aria-label="Drag field" ondragstart={e=>{drag=i;e.dataTransfer?.setData('text/plain',f.key)}} ondragend={()=>drag=-1}><Grip size={16}/></button>
              <input class="input input-sm min-w-28 flex-1" aria-label="Field name" maxlength="40" bind:value={f.label}/>
              {#if f.key.startsWith('x')}
                <select class="select select-sm w-24" aria-label="Show field" value={f.cue?'cue':'answer'} onchange={e=>f.cue=e.currentTarget.value==='cue'}><option value="cue">Question</option><option value="answer">Answer</option></select>
                <button type="button" class="btn btn-ghost btn-xs" aria-label="Remove field" disabled={!!values[f.key]} onclick={()=>draft.fields.splice(i,1)}>×</button>
              {:else}<span class="text-xs">{f.cue?'Question':'Answer'}</span>{/if}
              <button type="button" class="btn btn-xs" aria-label="Move up" disabled={!i} onclick={()=>move(i,i-1)}>↑</button>
              <button type="button" class="btn btn-xs" aria-label="Move down" disabled={i===draft.fields.length-1} onclick={()=>move(i,i+1)}>↓</button>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button type="button" class="btn btn-xs font-bold aria-pressed:btn-primary" aria-label="Bold field" aria-pressed={!!f.bold} onclick={()=>f.bold=!f.bold}>B</button>
              <input type="number" aria-label="Font size" min="12" max="48" class="input input-xs w-16" placeholder="20" bind:value={f.size}/>
              <input type="color" aria-label="Text color" class="size-6" value={f.color||'#3975ce'} oninput={e=>f.color=e.currentTarget.value}/>
              {#if f.color}<button type="button" class="link text-xs" onclick={()=>delete f.color}>Reset</button>{/if}
              <select aria-label="Alignment" class="select select-xs w-24" value={f.align||'center'} onchange={e=>f.align=e.currentTarget.value as typeof f.align}><option value="center">Center</option><option value="start">Start</option><option value="end">End</option></select>
              <input aria-label="Voice language" title="Language code, e.g. en or it-IT. Blank for auto." class="input input-xs w-24" maxlength="32" placeholder="Auto voice" bind:value={f.lang}/>
            </div>
          </div>
        {/each}
        <button class="btn btn-sm btn-soft" type="button" disabled={draft.fields.length>=24} onclick={add}>+ Add field</button>
        <p class="text-xs opacity-70">Use language codes like en, fr or it for speech. Leave blank for automatic detection.</p>
        <div class="flex flex-wrap gap-3 text-sm">
          <label><input class="checkbox checkbox-xs" type="checkbox" checked disabled/> Forward</label>
          <label><input class="checkbox checkbox-xs" type="checkbox" bind:checked={draft.reverse} onchange={()=>direction='front'}/> Reverse</label>
          <label><input class="checkbox checkbox-xs" type="checkbox" bind:checked={draft.listen} onchange={()=>direction='front'}/> Listening</label>
        </div>
      </fieldset>
      <div class="min-w-0 space-y-4 lg:sticky lg:top-0 lg:self-start">
        <div class="flex items-center justify-between">
          <select class="select select-sm w-32" aria-label="Preview direction" bind:value={direction}>{#each directions(draft) as d}<option value={d}>{d==='front'?'Forward':d==='listen'?'Listening':'Reverse'}</option>{/each}</select>
          <button type="button" class="btn btn-sm btn-ghost" onclick={()=>phone=!phone}>{phone?'Desktop':'Phone'} preview</button>
        </div>
        <div class={['mx-auto rounded-2xl bg-base-200 p-5 text-center',phone?'max-w-64':'']}>
          {#if direction==='listen'}Play prompt{:else}<TemplateFace layout={draft} {values} {direction} sample preview/>{/if}
          <hr class="my-4 border-base-300"/>
          <TemplateFace layout={draft} {values} {direction} sample preview answer/>
        </div>
        <p class="text-sm">{directions(draft).length} independently scheduled {directions(draft).length===1?'card':'cards'} per note. Saved templates apply to future notes. Save this note to apply its changes.</p>
        {#if !valid}<p role="alert" class="text-error text-sm">Use unique field names, valid language codes and sizes from 12 to 48.</p>{/if}
        {#if error}<p role="alert" class="text-error text-sm">{error}</p>{/if}
        <button type="button" class="btn btn-primary w-full" disabled={busy||!valid||revision<0} onclick={save}>{busy?'Saving…':items.some(l=>l.name===draft.name)?'Update template':'Save template'}</button>
      </div>
    </div>
  </div>
</dialog>
{/if}
