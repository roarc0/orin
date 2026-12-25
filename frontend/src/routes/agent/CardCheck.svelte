<script lang="ts">
  import { agentClient } from '#lib/api/client.ts';
  import type { Model, InspectCardResponse } from '$api/agent/v1/agent_pb.js';
  import CardText from '#lib/components/CardText.svelte';

  let { id, number, card, model, disabled, reason, apply }:{
    id:string; number:number; card:{front:string;back:string}; model:Model|null;
    disabled:boolean; reason:string; apply:(front:string,back:string)=>void
  }=$props();
  let checking=$state(false);
  let result=$state.raw<InspectCardResponse>();
  let error=$state('');
  async function check(){
    if(!model || checking) return;
    checking=true;
    error='';
    try {
      result=await agentClient.inspectCard({jobId:id,number,front:card.front,back:card.back,model:model.name,endpoint:model.endpoint},{timeoutMs:95000});
    } catch {error='Could not check this card. Try again.'}
    finally {checking=false}
  }
</script>

<div class="space-y-2 rounded-lg bg-base-200 p-3">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <strong>{reason || 'Check clarity and accuracy'}</strong>
    <button class="btn btn-xs btn-soft btn-primary" disabled={disabled || checking || model?.status!=='ready' || !card.front.trim() || !card.back.trim()} onclick={check}>{checking?'Checking…':'Check with AI'}</button>
  </div>
  {#if !result}
    <p class="text-base-content/70">Sends this draft and its cited passage to {model?.name || 'the selected model'}.</p>
  {:else}
    <p role="status">{result.reason}</p>
    {#if result.front}
      <div class="rounded-lg bg-base-100 p-2 text-sm [overflow-wrap:anywhere]">
        <p dir="auto"><CardText text={result.front}/></p>
        <p dir="auto" class="mt-1 text-base-content/75"><CardText text={result.back}/></p>
      </div>
      <button class="btn btn-sm btn-soft" disabled={disabled || checking} onclick={()=>result && apply(result.front,result.back)}>Use suggestion</button>
    {/if}
  {/if}
  {#if error}<p role="alert">{error}</p>{/if}
</div>
