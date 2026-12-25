<script lang="ts">
  import CardText from './CardText.svelte';
  import ClozePrompt from './ClozePrompt.svelte';
  import { tick, onDestroy } from 'svelte';
  import { ConnectError } from '@connectrpc/connect';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import X from '@lucide/svelte/icons/x';
  import ArrowUp from '@lucide/svelte/icons/arrow-up';
  import { agentClient } from '#lib/api/client.ts';
  import { refreshJobs } from '#lib/agent.svelte.ts';
  import type { ReviewCard } from '$api/review/v1/review_pb.js';
  import type { Job, Model } from '$api/agent/v1/agent_pb.js';

  let { card, dock=false, missed = false, lapses=0, onedit }: {dock?:boolean;card:Pick<ReviewCard,'id'|'fields'|'cardType'>; lapses?:number; missed?:boolean; onedit:(id:string,front:string,back:string)=>void} = $props();
  const options = [
    ['Explain', 'Explain this card simply, including grammar and pronunciation when relevant.'],
    ['Examples', 'Give two natural examples with translations where appropriate.'],
    ['My mistake', 'What are common mistakes here and how can I avoid them?'],
    ['Mnemonic', 'Give me a memorable way to recall this.'],
    ['Improve answer', 'Improve the answer using our conversation. Make the key fact stand out and add a useful example if appropriate.', 'improve'],
    ['Rewrite', 'Propose a clearer version of this card.', 'rewrite'],
    ['Split', 'Split this into two simpler cards.', 'split'],
    ['Related cards', 'Propose three related practice cards.', 'related'],
  ];
  import JobDetail from '../../routes/agent/JobDetail.svelte';
  let workspace=$state('');
  let includeChat=$state(false);
  let dialog: HTMLDialogElement;
  let docked=$state(false);
  let opened=$state(false);
  let thread = $state<HTMLDivElement>();
  let model = $state.raw<Model>();
  let question = $state('');
  let busy = $state('');
  let error = $state('');
  let turns = $state.raw<{request:string; reply:string; proposal?:Job}[]>([]);
  let controller: AbortController | undefined;
  onDestroy(() => controller?.abort());

  async function open() {
    if(!dialog.open) {
      docked=dock && matchMedia('(min-width: 1100px)').matches;
      opened=true;
      await tick();
      if(docked) dialog.show();
      else dialog.showModal();
    }
    busy = 'Connecting…';
    error = '';
    try {
      model = await agentClient.getModel({}, {timeoutMs:8000});
      if (model.status !== 'ready') error = 'Model unavailable. Check the Agent page and reconnect.';
    } catch { error = 'Could not reach the model.'; model = undefined; }
    finally { busy = ''; }
  }

  function escape(event:KeyboardEvent){
    if(opened && docked && event.key==='Escape' && !document.querySelector('dialog:modal') && busy!=='Saving…')dialog.close();
  }

  async function handoff() {
    if (busy || !model) return;
    busy='Saving discussion…';
    error='';
    try {
      const result=await agentClient.tutor({cardId:card.id,model:model.name,endpoint:model.endpoint,
        action:'workspace',question:'Continue in Agent',conversation:includeChat?turns.slice(-4).map(({request,reply})=>({request,reply})):[]});
      workspace=result.proposal!.id;
      void refreshJobs();
    } catch {error='Could not save this discussion. Check Agent history before trying again.';}
    finally {busy='';}
  }

  async function ask(request:string, action = 'ask') {
    if (!request.trim() || busy || !model) return;
    busy = 'Thinking…';
    error = '';
    controller = new AbortController();
    try {
      const result = await agentClient.tutor({cardId:card.id, model:model.name, endpoint:model.endpoint, action,
        question:request.trim(), conversation:turns.slice(-4).map(({request,reply})=>({request,reply}))},
        {signal:controller.signal, timeoutMs:95000});
      turns = [...turns, {request,reply:result.answer,proposal:result.proposal}];
      if (question === request || action!=='ask') question = '';
      if (result.proposal) void refreshJobs();
      await tick();
      thread?.lastElementChild?.scrollIntoView({block:'start'});
    } catch(e) {
      if (!controller.signal.aborted) error = e instanceof ConnectError ? e.rawMessage : 'Could not get an answer. Try again.';
    } finally { busy = ''; }
  }

  async function decide(job:Job, i:number, approve:boolean) {
    if (busy) return;
    busy = 'Saving…';
    error = '';
    const c = job.cards[i];
    try {
      const saved = await agentClient.reviewJob({id:job.id,reviewVersion:job.reviewVersion,changes:[{number:i+1,approve,front:c.front,back:c.back}]});
      turns = turns.map(t => t.proposal === job ? {...t,proposal:saved} : t);
      if (approve && c.noteId) onedit(c.noteId,c.front,c.back);
      void refreshJobs();
    } catch(e) { error = e instanceof ConnectError ? e.rawMessage : 'Check the Agent inbox before retrying.'; }
    finally { busy = ''; }
  }
</script>
<svelte:window onkeydown={escape}/>

<button class="btn btn-soft btn-primary btn-sm" aria-expanded={opened} onclick={()=>opened?dialog.close():open()}><Sparkles size={15}/>{opened?'Hide tutor':lapses?'Rescue':missed ? 'Help with last miss' : 'Ask tutor'}</button>
<dialog class={docked?'tutor-docked bg-base-100 text-left text-base-content':'modal tutor-panel justify-items-end text-left'} aria-label="Card tutor" bind:this={dialog} onclose={() => {opened=false;controller?.abort()}}
  oncancel={e => { if (busy === 'Saving…') e.preventDefault(); }}>
  <div class={['flex h-dvh max-h-dvh w-full flex-col gap-4 overflow-auto rounded-none p-4 sm:p-6', docked?'':'modal-box', workspace?'max-w-5xl':'max-w-lg']}>
    <div class="flex items-center justify-between">
      <h2 class="flex items-center gap-2 text-lg font-semibold"><Sparkles size={19} class="text-primary"/>{lapses?"Rescue this card":"Card tutor"}</h2>
      <button class="btn btn-ghost btn-sm btn-square" disabled={busy === 'Saving…'} aria-label="Close tutor" onclick={() => dialog.close()}><X size={18}/></button>
    </div>
    {#if workspace}
      <div class="flex items-center justify-between">
        <button class="btn btn-ghost btn-sm" onclick={()=>workspace=''}>Back to chat</button>
        <a class="link text-sm" href="/agent?job={workspace}" target="_blank" rel="noopener">Open Agent ↗</a>
      </div>
      {#key workspace}<JobDetail id={workspace} model={model??null} {onedit} onjob={id=>workspace=id}/>{/key}
    {:else}
    <div class="min-h-16 flex-1 space-y-4 overflow-y-auto text-sm leading-relaxed [overflow-wrap:anywhere]" bind:this={thread} aria-live="polite">
      {#if !turns.length || !turns[0].proposal?.cards[0]?.noteId}
      <div class="rounded-xl bg-base-200 p-3">
        <p dir="auto" class="font-semibold">{#if card.cardType==='cloze'}<ClozePrompt text={card.fields.text || card.fields.front || card.fields.field_1} revealed/>{:else}<CardText text={card.fields.front || card.fields.field_1 || ""}/>{/if}</p>
        <p dir="auto" class="whitespace-pre-wrap [unicode-bidi:plaintext]"><CardText text={card.fields.back || card.fields.field_2 || ""}/></p>
      </div>
      {/if}
      {#if lapses}
        <p><strong>{lapses} lapses.</strong> Look for a confusing cue, several facts competing for attention or an answer that needs an example. Check any suggested changes before approving.</p>
        {#if !turns.length && model?.status==='ready'}
          <button class="btn btn-primary btn-sm" disabled={!!busy} onclick={()=>ask('I repeatedly miss this card. What could be confusing? Suggest a clearer version.','rescue')}>Diagnose and simplify</button>
        {/if}
      {/if}
      {#each turns as t}
        <div class="space-y-2">
          <p class="ml-auto w-fit rounded-xl bg-primary/10 px-3 py-2" dir="auto">{t.request}</p>
          <p class="whitespace-pre-wrap" dir="auto">{t.reply}</p>
          {#if t.proposal}
            {const job = $derived(t.proposal)}
            {#each job.cards as c, i}
              {#if c.noteId}
                <div class="my-2 rounded-xl bg-base-200 p-3">
                  <p class="text-xs font-semibold text-base-content/65">Original</p>
                  <p dir="auto"><CardText text={c.originalFront}/></p>
                  <p dir="auto" class="whitespace-pre-wrap"><CardText text={c.originalBack}/></p>
                </div>
              {/if}
              <div class="rounded-xl border border-base-300 p-3">
                <p class="text-xs font-semibold text-primary">{c.noteId ? 'Edit current card' : 'Add new card'}</p>
                <p dir="auto" class="font-medium"><CardText text={c.front}/></p><p dir="auto" class="whitespace-pre-wrap"><CardText text={c.back}/></p>
                {#if c.decision}<p class="mt-1 text-xs">{c.decision === 'approved' ? 'Saved to deck' : 'Rejected'}</p>
                {:else}
                  <div class="mt-2 flex gap-2">
                    <button class="btn btn-primary btn-sm" disabled={!!busy} onclick={() => decide(job,i,true)}>Approve</button>
                    <button class="btn btn-ghost btn-sm" disabled={!!busy} onclick={() => decide(job,i,false)}>Reject</button>
                  </div>
                {/if}
              </div>
            {/each}
            <a class="link text-xs" target="_blank" rel="noopener" href="/agent?job={job.id}">Edit or undo in Agent ↗</a>
          {/if}
        </div>
      {/each}
    </div>
    {#if model?.status === 'ready'}
      <div class="flex flex-wrap gap-1">
        {#each options as [label,request,action]}
          <button class="btn btn-sm rounded-full border-base-300 bg-base-100 px-2 text-xs" disabled={!!busy} onclick={() => ask(action && question.trim() ? request+' '+question.trim() : request,action)}>{label}</button>
        {/each}
      </div>
      <form class="flex items-end gap-2" onsubmit={e=>{ e.preventDefault(); void ask(question); }}>
        <input class="input min-w-0 flex-1" aria-label="Ask about this card" placeholder="Ask about this card…" maxlength="900" bind:value={question} disabled={!!busy}/>
        <button class="btn btn-square btn-primary" aria-label="Send question" disabled={!!busy || !question.trim()}><ArrowUp size={18}/></button>
      </form>
      <div class="flex flex-wrap items-center gap-2">
        <button class="btn btn-soft btn-sm" disabled={!!busy} onclick={handoff}>Save card & open Agent</button>
        {#if turns.length}<label class="flex items-center gap-2 text-xs"><input type="checkbox" class="checkbox checkbox-xs" bind:checked={includeChat}/> Include last {Math.min(turns.length,4)} exchanges</label>{/if}
      </div>
      <p class="text-xs text-base-content/70">{model.local ? 'Local' : 'Remote'} · {model.name} receives this card and recent chat only. Proposals stay in Agent.</p>
    {/if}
    {/if}
    {#if busy}<p role="status" class="text-sm">{busy}</p>{/if}
    {#if error}<p class="text-sm text-error" role="alert">{error} <button class="link" onclick={open}>Reconnect</button></p>{/if}
  </div>
</dialog>

<style>
  .tutor-docked {
    position: fixed;
    inset: 0 0 0 auto;
    margin: 0;
    z-index: 30;
    width: min(100vw,25rem);
    height: 100dvh;
    max-height: none;
    border-left: 1px solid var(--color-base-300);
    box-shadow: -8px 0 32px rgb(0 0 0 / 4%);
  }
</style>
