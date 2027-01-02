<script lang="ts">
  import { tick } from 'svelte';
  import { goto, afterNavigate } from '$app/navigation';
  import { deckClient } from '#lib/api/client.ts';
  import { activity, isActive, inbox, pendingCount, refreshJobs } from '#lib/agent.svelte.ts';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import Search from '@lucide/svelte/icons/search';
  import Activity from '@lucide/svelte/icons/activity';
  import X from '@lucide/svelte/icons/x';

  let {account}:{account:()=>void}=$props();
  let dialog:HTMLDialogElement;
  let input:HTMLInputElement;
  let tray:HTMLDivElement;
  let decks=$state.raw<Deck[]>([]);
  let query=$state('');
  let index=$state(0);
  let failed=$state(false);
  const running=$derived(activity.jobs.filter(isActive));
  const pending=$derived(pendingCount(inbox()));
  const jobs=$derived(activity.jobs.filter(j=>isActive(j)||j.pending||j.status==='planned'));
  const term=$derived(query.trim().toLowerCase());
  const actions=$derived([
    ['Start a study session','/review'],
    ['Study 10 due cards','/review?session=quick'],
    ['Custom session & scheduling','/review'],
    ['Create a deck','/decks?create=1'],
    ['Start an Agent request','/agent'],
    ['Review proposals','/agent?inbox=all'],
    ['Browse cards','/browse'],
    ['Statistics','/stats'],
    ['Import, export & backup','/transfer'],
    ['Account & theme','account'],
    ...decks.flatMap(d=>[
      ['Open '+d.name,'/decks/'+d.id],
      ...(!d.archived && d.cardCount ? [[(d.dueCount?'Study ':'Practice ')+d.name,d.dueCount?'/review?pick='+d.id:'/review?deck='+d.id+'&practice=1'],['Audit '+d.name,'/agent?deck='+d.id+'&audit=1']]:[])
    ])
  ]);
  const results=$derived([
    ...actions.filter(([label])=>label.toLowerCase().includes(term)).slice(0,40),
    ...(term ? [['Search cards for “'+query.trim()+'”','/browse?q='+encodeURIComponent(query.trim())]] : [])
  ]);

  async function open() {
    tray.hidePopover();
    index=0;
    query='';
    failed=false;
    dialog.showModal();
    input.focus();
    try { decks=(await deckClient.listDecks({})).decks; }
    catch { failed=true; decks=[]; }
  }

  function run(url:string) {
    dialog.close();
    if (url==='account') account();
    else void goto(url);
  }

  async function key(e:KeyboardEvent) {
    if (e.isComposing) return;
    if (e.key==='Enter' && results[index]) {e.preventDefault();run(results[index][1]);return;}
    if (!['ArrowUp','ArrowDown'].includes(e.key)) return;
    e.preventDefault();
    index=(index+(e.key==='ArrowDown'?1:-1)+results.length)%results.length;
    await tick();
    document.getElementById('action-'+index)?.scrollIntoView({block:'nearest'});
  }
  afterNavigate(()=>{tray?.hidePopover?.();dialog?.close();});
</script>

<svelte:window onkeydown={e=>{
  if ((e.metaKey||e.ctrlKey) && e.key.toLowerCase()==='k' && !document.querySelector('dialog[open]')) {
    e.preventDefault(); void open();
  }
}}/>

<button class="btn btn-ghost btn-sm gap-2 rounded-full" aria-label="Command palette" aria-keyshortcuts="Meta+k Control+k" onclick={open}>
  <Search size={17}/><kbd class="hidden rounded border border-base-300 px-1 text-xs lg:block">⌘ K</kbd>
</button>
<button class="btn btn-ghost btn-circle btn-sm relative" aria-label="Agent activity" popovertarget="activity-tray" onclick={refreshJobs}>
  <Activity size={18}/>
  {#if running.length || pending}<span class="absolute -top-1 -right-1 rounded-full bg-primary px-1 text-[10px] text-primary-content">{running.length||pending}</span>{/if}
</button>
<div id="activity-tray" popover="auto" bind:this={tray} class="surface fixed inset-auto top-16 right-3 z-50 m-0 max-h-[70dvh] w-[min(22rem,94vw)] overflow-auto rounded-2xl p-4 text-sm text-base-content shadow-lg lg:right-[max(2rem,calc(50vw-32rem))]">
  <div class="mb-3 flex items-center justify-between">
    <strong>Agent activity</strong>
    <a class="link text-primary" href="/agent?inbox=all">{pending} pending</a>
  </div>
  {#if activity.failed}<button class="link" onclick={refreshJobs}>Couldn’t load jobs. Retry</button>
  {:else if activity.loading}<p>Checking jobs…</p>
  {:else}
    {#each jobs as job (job.id)}
      <a class="block rounded-lg px-2 py-3 hover:bg-base-200" href="/agent?job={job.id}">
        <p class="truncate font-medium">{job.title}</p>
        <p class="truncate text-xs opacity-70">{job.status==='planned'?'Review plan':isActive(job)?job.step+' · '+job.completed+'/'+job.total:job.pending+' pending'}</p>
        {#if isActive(job)}<progress class="progress progress-primary h-1" aria-label="Job progress" max={job.total} value={job.completed}></progress>{/if}
      </a>
    {:else}<p class="py-2 text-base-content/70">No active jobs or pending cards.</p>{/each}
  {/if}
  <a class="btn btn-soft btn-sm mt-3 w-full" href="/agent">All conversations</a>
</div>

<dialog class="modal items-start pt-[10dvh]" aria-label="Command palette" bind:this={dialog}>
  <div class="modal-box max-w-xl rounded-2xl p-3">
    <div class="flex items-center gap-3 border-b border-base-300 px-2 pb-3">
      <Search size={19}/>
      <input class="min-w-0 flex-1 outline-none" bind:this={input} bind:value={query} oninput={()=>index=0}
        role="combobox" aria-controls="actions" aria-expanded="true" aria-activedescendant={'action-'+index}
        maxlength="450" aria-label="Find an action" placeholder="Find decks, commands or cards…" onkeydown={key}/>
      <button class="btn btn-ghost btn-square btn-sm" aria-label="Close commands" onclick={()=>dialog.close()}><X size={16}/></button>
    </div>
    {#if failed}<p class="p-2 text-sm text-error">Deck shortcuts unavailable.</p>{/if}
    <div id="actions" role="listbox" aria-label="Commands" class="mt-2 max-h-[55dvh] overflow-auto">
      {#each results as result,i}
        <button id={'action-'+i} role="option" aria-selected={index===i} tabindex="-1"
          class="flex w-full items-center justify-between gap-2 rounded-xl p-3 text-left text-sm hover:bg-base-200 aria-selected:bg-primary/10 aria-selected:text-primary"
          onclick={()=>run(result[1])}>
          <span class="truncate">{result[0]}</span>{#if index===i}<span aria-hidden="true">↵</span>{/if}
        </button>
      {/each}
    </div>
  </div>
</dialog>
