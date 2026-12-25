<script lang="ts">
  import Clipboard from '@lucide/svelte/icons/clipboard-paste';
  import { Code, ConnectError } from '@connectrpc/connect';
  import type { PasteRow } from '$api/note/v1/note_pb.js';
  import { noteClient } from '#lib/api/client.ts';
  import CardText from './CardText.svelte';

  let { deckId, onsaved }:{deckId:string; onsaved:()=>void}=$props();
  let dialog:HTMLDialogElement;
  let text=$state('');
  let rows=$state.raw<PasteRow[]>([]);
  let busy=$state(false);
  let error=$state('');
  let message=$state('');
  const ready=$derived(rows.filter(r=>!r.issue).map(r=>r.line));

  async function check(save=false) {
    if(busy || !text.trim() || (save && !ready.length)) return;
    busy=true;
    message=error='';
    try {
      const result=await noteClient.pasteNotes({deckId,text,lines:save?ready:[]});
      if(!save) {
        rows=result.rows;
        return;
      }
      const original=text.split(/\r?\n/);
      const skipped=result.rows.filter(r=>r.issue);
      text=skipped.map(r=>original[r.line-1]).join('\n');
      rows=[];
      message=result.saved+' '+(result.saved===1?'card':'cards')+' added.';
      if(skipped.length) message+=' Kept '+skipped.length+' skipped '+(skipped.length===1?'row':'rows')+' below.';
      if(result.saved) onsaved();
    } catch(e) {
      error=e instanceof ConnectError && [Code.InvalidArgument,Code.Aborted].includes(e.code)
        ? e.rawMessage : save?'Could not confirm the save. Preview again to check for existing cards.':'Could not check these rows. Try again.';
      rows=[];
    } finally {busy=false}
  }
</script>

<button class="btn btn-soft btn-sm" onclick={()=>dialog.showModal()}><Clipboard size={15}/>Paste a batch</button>
<dialog class="modal" bind:this={dialog} aria-label="Paste a batch" oncancel={e=>busy&&e.preventDefault()}>
  <div class="modal-box max-w-3xl space-y-4">
    <h2 class="text-xl font-semibold">Paste a batch</h2>
    <p class="text-sm text-base-content/70">Copy two columns from a spreadsheet, question first. Use one tab between sides and one row per card. Up to 200 basic cards.</p>
    {#if message}<p role="status" class="rounded-lg bg-primary/10 p-3 text-sm">{message}</p>{/if}
    {#if rows.length}
      <p class="text-sm" role="status"><strong>{ready.length} ready</strong> · {rows.length-ready.length} skipped</p>
      <div class="max-h-[48dvh] overflow-auto rounded-xl border border-base-300">
        <table class="table table-sm table-fixed">
          <thead class="sticky top-0 bg-base-200"><tr><th class="w-10">#</th><th>Front</th><th>Back</th><th class="w-24">Status</th></tr></thead>
          <tbody>
            {#each rows as row}
              <tr class={[row.issue && 'bg-warning/10','[overflow-wrap:anywhere]']}>
                <td>{row.line}</td>
                <td dir="auto"><CardText text={row.front}/></td>
                <td dir="auto"><CardText text={row.back}/></td>
                <td class="text-xs font-medium">{row.issue||'Ready'}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <p class="text-xs text-base-content/70">Matching questions are skipped even when the answer differs. Skipped rows stay available to edit.</p>
    {:else}
      <textarea class="textarea min-h-44 w-full font-mono text-sm" aria-label="Tab-separated cards" placeholder={'Bonjour\tHello\nMerci\tThank you'}
        disabled={busy} bind:value={text} oninput={()=>{error=message=''}}></textarea>
    {/if}
    {#if error}<p role="alert" class="text-sm text-error">{error}</p>{/if}
    <div class="flex flex-wrap justify-end gap-2">
      <button class="btn btn-ghost" disabled={busy} onclick={()=>dialog.close()}>Close</button>
      {#if rows.length}
        <button class="btn btn-soft" disabled={busy} onclick={()=>rows=[]}>Edit rows</button>
        <button class="btn btn-primary" disabled={busy||!ready.length} onclick={()=>check(true)}>{busy?'Adding…':'Add '+ready.length+(ready.length===1?' card':' cards')}</button>
      {:else}
        <button class="btn btn-primary" disabled={busy||!text.trim()} onclick={()=>check()}>{busy?'Checking…':'Preview'}</button>
      {/if}
    </div>
  </div>
</dialog>
