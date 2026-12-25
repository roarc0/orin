<script lang="ts">
  import { untrack } from 'svelte';
  import { ConnectError } from '@connectrpc/connect';
  import { agentClient } from '#lib/api/client.ts';
  import type { Job } from '$api/agent/v1/agent_pb.js';
  let {job,done}:{job:Job;done:()=>void}=$props();
  let text=$state(untrack(()=>job.outline.join('\n')));
  let query=$state(untrack(()=>job.query));
  let additions=$state(untrack(()=>job.additionsOnly));
  let sending=$state(false);
  let error=$state('');
  const topics=$derived(text.split('\n').map(s=>s.trim()).filter(Boolean));
  const max=$derived(Math.min(12,job.target));
  async function approve(){
    if(sending) return;
    sending=true;
    try{
      await agentClient.approvePlan({id:job.id,outline:topics,query,additionsOnly:additions});
      done();
    }catch(e){error=e instanceof ConnectError?e.rawMessage:'Could not start. Reload to check the plan.'}
    finally{sending=false}
  }
</script>

<fieldset class="space-y-4 rounded-2xl bg-base-200 p-4 text-sm" disabled={sending}>
  <h3 class="font-semibold text-base">Review plan · {job.target} {job.cloze?'cloze ':''}{job.target===1?'card':'cards'}</h3>
  <label class="block">Topics in order · one per line
    <textarea class="textarea mt-1 min-h-32 w-full" bind:value={text} aria-label="Study outline"></textarea>
  </label>
  <p class="text-xs text-base-content/70">Use 1–{max} topics, up to 200 characters each. Cards are divided across these topics.</p>
  {#if job.searchProvider}
    <label class="block">Public query for {job.searchProvider}
      <input class="input mt-1 w-full" bind:value={query} maxlength="100" placeholder="Leave empty to skip web search"/>
    </label>
    <p class="text-xs">Only this query goes to the search provider. Use up to ten words and leave out private details.</p>
  {/if}
  {#if job.destination && !job.additionsOnly}
    <label class="flex items-center gap-2"><input class="checkbox checkbox-sm" type="checkbox" bind:checked={additions}/>Propose new cards only</label>
  {/if}
  <p>Each change still needs your approval before it enters the deck.</p>
  {#if error}<p class="text-error" role="alert">{error}</p>{/if}
  <button class="btn btn-primary" disabled={!topics.length||topics.length>max||topics.some(t=>[...t].length>200)||query.trim().split(/\s+/).length>10||query.includes('@')} onclick={approve}>{sending?'Starting…':'Approve plan & start'}</button>
</fieldset>
