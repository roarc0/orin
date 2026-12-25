<script lang="ts">
  import {agentClient} from '#lib/api/client.ts';
  import {plain} from '#lib/format.ts';
  import {onMount} from 'svelte';
  import type {Layout} from '#lib/templates.ts';
  import CardText from './CardText.svelte';
  let {layout,values,apply}:{layout:Layout;values:Record<string,string>;apply:(key:string,value:string)=>void}=$props();
  let key=$state('back'),busy=$state(false),suggestion=$state(''),error=$state(''),snapshot=$state('');
  let model=$state<Awaited<ReturnType<typeof agentClient.getModel>>>();
  onMount(()=>{void agentClient.getModel({}).then(m=>model=m).catch(()=>{})});
  async function suggest(){
    if(!model || busy)return;
    busy=true;error=suggestion='';
    snapshot=JSON.stringify([layout,values]);
    try{
      const data=Object.fromEntries(layout.fields.map(f=>[f.key,plain(values[f.key]||'').slice(0,1500)]));
      const result=await agentClient.suggestField({key,layout:JSON.stringify(layout),values:data,model:model.name,endpoint:model.endpoint});
      suggestion=result.value;
    }catch{error='Could not suggest a value. Check the model and retry.'}
    finally{busy=false}
  }
</script>
{#if model?.status==='ready'}
  <div class="mt-3 space-y-2 text-sm">
    <div class="flex flex-wrap items-center gap-2">
      <select aria-label="Field to improve" class="select select-sm w-auto" disabled={busy} bind:value={key} onchange={()=>suggestion=''}>
        {#each layout.fields as f}<option value={f.key}>{f.label}</option>{/each}
      </select>
      <button type="button" class="btn btn-sm btn-soft btn-primary" disabled={busy || !values.front && !values.back} onclick={suggest}>{busy?'Thinking…':'Suggest with AI'}</button>
      <span class="text-xs opacity-70">Sends note text to {model.name} · {model.local?'local':'remote'}</span>
    </div>
    {#if suggestion && snapshot===JSON.stringify([layout,values])}
      <div class="space-y-2 rounded-xl bg-primary/10 p-3">
        <p dir="auto" class="whitespace-pre-wrap"><CardText text={suggestion}/></p>
        <button type="button" class="btn btn-sm btn-primary" onclick={()=>{apply(key,suggestion);suggestion=''}}>Use suggestion</button>
        <button type="button" class="btn btn-sm btn-ghost" onclick={()=>suggestion=''}>Dismiss</button>
      </div>
    {/if}
    {#if error}<p role="alert">{error}</p>{/if}
  </div>
{/if}
