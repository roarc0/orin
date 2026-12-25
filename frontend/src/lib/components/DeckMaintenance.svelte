<script lang="ts">
  import type { Note, NoteChange } from '$api/note/v1/note_pb.js';
  import { noteClient } from '#lib/api/client.ts';
  import { combinedBack, duplicateSets } from '#lib/maintenance.ts';
  import { plain } from '#lib/format.ts';
  import CardText from './CardText.svelte';

  let { notes,deckId,refresh }:{notes:Note[];deckId:string;refresh:()=>Promise<void>}=$props();
  const groups=$derived(duplicateSets(notes));
  const weak=$derived(notes.filter(n=>!n.suspended && n.lapses>=2));
  let dialog:HTMLDialogElement;
  let group=$state.raw<Note[]>([]);
  let keep=$state('');
  let back=$state('');
  let saving=$state(false);
  let error=$state('');
  let undo=$state.raw<NoteChange[]>([]);
  const primary=$derived(group.find(n=>n.id===keep));

  function select(n:Note){
    keep=n.id;
    back=combinedBack([n,...group.filter(other=>other.id!==n.id)]);
  }
  async function save(reverting=false){
    saving=true;
    error='';
    try{
      const changes=reverting ? undo : group.map(n=>({
        id:n.id,revision:n.revision,...(n.id===keep ? {back:back.trim(),flagged:group.some(item=>item.flagged)} : {trashed:true})
      }));
      const result=await noteClient.batch({changes});
      undo=reverting?[]:result.undo;
      dialog.close();
      await refresh();
    }catch{error='Could not confirm changes. Reload and check these notes before trying again.'}
    finally{saving=false}
  }
</script>

{#if weak.length || groups.length || undo.length}
  <section class="surface space-y-3 rounded-2xl p-4 text-sm">
    <div class="flex flex-wrap items-center gap-3">
      <h2 class="mr-auto font-semibold">Deck health</h2>
      {#if weak.length}
        <a class="link text-primary" href={'/browse?filter=difficult&deck='+deckId}>Repeated misses · {weak.length}</a>
        <a class="btn btn-soft btn-sm" href={'/review?deck='+deckId+'&session=custom&focus=weak&cards=10'}>Practice weak cards</a>
        <a class="btn btn-soft btn-primary btn-sm" href={'/agent?deck='+deckId+'&audit=1&weak=1'}>Rewrite with AI</a>
      {/if}
    </div>
    {#if groups.length}
      <details>
        <summary class="cursor-pointer">Repeated questions · {groups.length}</summary>
        <div class="mt-2 max-h-60 divide-y divide-base-300 overflow-auto">
          {#each groups as set}
            <div class="flex items-center gap-3 py-2">
              <span class="min-w-0 flex-1 truncate" dir="auto">{plain(set[0].fields.front)}</span>
              <button class="btn btn-sm btn-soft" disabled={saving} onclick={()=>{group=set.slice(0,40);select(group[0]);error='';dialog.showModal()}}>Compare {Math.min(40,set.length)}</button>
            </div>
          {/each}
        </div>
      </details>
    {/if}
    {#if undo.length}
      <p role="status">Merged {undo.length} notes. <button class="link" disabled={saving} onclick={()=>save(true)}>Undo merge</button></p>
    {/if}
    {#if error}<p role="alert">{error}</p>{/if}
  </section>
{/if}
<dialog class="modal" bind:this={dialog} aria-label="Compare notes" oncancel={e=>saving && e.preventDefault()}>
  <form class="modal-box max-w-2xl space-y-4" onsubmit={e=>{e.preventDefault();void save()}}>
    <h2 class="text-xl font-semibold">Compare notes</h2>
    <p class="text-sm">Select the question and schedule to keep. Other notes move to Trash with their history. Only the selected note’s sources are kept on the merged card.</p>
    <fieldset class="max-h-64 space-y-2 overflow-auto" disabled={saving}>
      {#each group as n}
        <label class="flex cursor-pointer gap-3 rounded-xl border border-base-300 p-3 has-checked:border-primary has-checked:bg-primary/5">
          <input type="radio" name="keep" class="radio radio-sm radio-primary" checked={keep===n.id} onchange={()=>select(n)}/>
          <span class="min-w-0 text-sm [overflow-wrap:anywhere]">
            <strong dir="auto"><CardText text={n.fields.front}/></strong>
            <span class="block whitespace-pre-wrap" dir="auto"><CardText text={n.fields.back}/></span>
            <span class="text-xs opacity-70">{n.reviewCount} reviews · {n.lapses} lapses {n.suspended?'· Suspended':''}</span>
          </span>
        </label>
      {/each}
    </fieldset>
    <label class="block text-sm font-medium">Merged answer
      <textarea class="textarea mt-1 min-h-24 w-full" dir="auto" bind:value={back} disabled={saving}></textarea>
    </label>
    {#if primary}
      <div class="rounded-xl bg-base-200 p-3 text-sm [overflow-wrap:anywhere]">
        <p dir="auto" class="font-semibold"><CardText text={primary.fields.front}/></p>
        <p dir="auto" class="mt-1 whitespace-pre-wrap"><CardText text={back}/></p>
      </div>
    {/if}
    {#if error}<p role="alert">{error}</p>{/if}
    <div class="flex justify-end gap-2">
      <button type="button" class="btn btn-ghost" disabled={saving} onclick={()=>dialog.close()}>Cancel</button>
      <button class="btn btn-primary" disabled={saving || !plain(back) || !primary}>Merge {group.length} notes</button>
    </div>
  </form>
</dialog>
