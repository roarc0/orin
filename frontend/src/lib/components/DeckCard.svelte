<script lang="ts">
  import {notify} from '#lib/notice.svelte.ts';
  import Pin from '@lucide/svelte/icons/pin';
  import Copy from '@lucide/svelte/icons/copy';
  import Archive from '@lucide/svelte/icons/archive';
  import { topics,topicColor } from '#lib/library.ts';
  import MoreVertical from '@lucide/svelte/icons/ellipsis-vertical';
  import Search from '@lucide/svelte/icons/search';
  import Pencil from '@lucide/svelte/icons/pencil';
  import Inbox from '@lucide/svelte/icons/inbox';
  import Download from '@lucide/svelte/icons/download';
  import Trash2 from '@lucide/svelte/icons/trash';
  import ArrowRight from '@lucide/svelte/icons/arrow-right';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import { TransferFormat, TransferScope } from '$api/transfer/v1/transfer_pb.js';
  import { transferClient,noteClient } from '#lib/api/client.ts';
  import { deckIcon, deckTint } from '#lib/deckAppearance.ts';
  import { saveFile } from '#lib/download.ts';
  import { inbox, pendingCount } from '#lib/agent.svelte.ts';

  let { deck, colors={}, onedit, ondelete,compact,organize,saving }: {
    colors?:Record<string,string>;
    compact:boolean;
    saving:boolean;
    organize:(deck:Deck,action:'pin'|'archive'|'copy')=>void;
    deck: Deck;
    onedit: (deck: Deck) => void;
    ondelete: (deck: Deck) => void;
  } = $props();

  let exporting = $state(false);
  let exportError = $state('');
  const Icon = $derived(deckIcon(deck.icon));
  const drafts = $derived(inbox(deck.id));

  function closeMenu() {
    (document.activeElement as HTMLElement | null)?.blur();
  }

  let preview:HTMLDialogElement;
  let summary=$state('');
  async function previewAnki(){
    closeMenu();
    exporting=true;exportError='';
    try{
      const {notes}=await noteClient.listNotes({deckId:deck.id});
      const custom=notes.filter(n=>n.fields.orin_layout).length;
      const outside=notes.filter(n=>Object.keys(n.fields).some(k=>!['front','back','text','orin_layout','anki_tags','anki_model','anki_guid'].includes(k) && !/^x[0-9]+$/.test(k))).length;
      const missing=notes.filter(n=>Object.values(n.fields).some(v=>v.includes('[media unavailable]'))).length;
      summary=notes.length+(notes.length===1?' note · ':' notes · ')+custom+' structured · '+missing+' missing media. '+outside+' notes have additional fields or source metadata that may be omitted.';
      preview.showModal();
    }catch{exportError='Could not inspect notes. Retry export.'}
    finally{exporting=false}
  }
  async function exportDeck(format: TransferFormat) {
    closeMenu();
    if (exporting) return;
    exporting = true;
    exportError = '';
    try {
      const res = await transferClient.createExport({ format, scope: TransferScope.DECK, scopeId: deck.id });
      const isPackage = format === TransferFormat.ANKI_APKG;
      const fallback = deck.name + (isPackage ? '.apkg' : '.json');
      saveFile(res.data, res.fileName || fallback, isPackage ? 'application/zip' : 'application/json');
      notify('Download started');
    } catch {
      notify('Export failed. Try again.',true);
      exportError = 'Export failed. Try again.';
    } finally {
      exporting = false;
    }
  }
</script>

<article class={['surface flex min-w-0 flex-col gap-3 rounded-2xl shadow-none transition-colors hover:border-primary/40',compact?'p-3 sm:flex-row sm:items-center':'p-4 sm:gap-4 sm:p-5']}>
  <div class="flex items-center justify-between gap-2">
    <span class="grid size-9 place-items-center rounded-xl {deck.color ? '' : 'text-base-content/55'}" style={deckTint(deck.color)}>
      <Icon size={20} />
    </span>
    {#if exporting}
      <span class="ml-auto flex items-center gap-1.5 text-xs text-base-content/65" role="status">
        <span class="loading loading-spinner loading-xs"></span> Exporting
      </span>
    {:else if deck.archived}<span class="ml-auto text-xs">Archived</span>
    {:else if deck.cardCount}
      <span class="ml-auto rounded-full px-3 py-1 text-xs font-semibold {deck.dueCount ? 'bg-primary/10 text-base-content' : 'bg-success/15'}">
        {deck.dueCount ? deck.dueCount + ' due' : 'Caught up'}
      </span>
    {/if}
    <div class="dropdown dropdown-end">
      <button class="btn btn-ghost btn-sm btn-square" type="button" disabled={saving} aria-label="Deck actions for {deck.name}">
        <MoreVertical size={18} />
      </button>
      <div class="dropdown-content z-10 mt-2 w-52 rounded-box border border-base-300 bg-base-100 p-1 shadow-lg">
        <a class="btn btn-ghost btn-sm w-full justify-start" href="/browse?deck={deck.id}"><Search size={16}/> Browse cards</a>
        <button class="btn btn-ghost btn-sm w-full justify-start" type="button" onclick={() => { closeMenu(); onedit(deck); }}>
          <Pencil size={16} /> Rename and style
        </button>
        <button class="btn btn-ghost btn-sm w-full justify-start" onclick={()=>{closeMenu();organize(deck,'pin')}}><Pin size={16}/> {deck.pinned?'Unpin':'Pin to top'}</button>
        <button class="btn btn-ghost btn-sm w-full justify-start" onclick={()=>{closeMenu();organize(deck,'copy')}} title="Copy notes with a fresh schedule"><Copy size={16}/> Duplicate</button>
        <button class="btn btn-ghost btn-sm w-full justify-start" onclick={()=>{closeMenu();organize(deck,'archive')}}><Archive size={16}/> {deck.archived?'Unarchive':'Archive'}</button>
        <button class="btn btn-ghost btn-sm w-full justify-start" type="button" disabled={exporting} onclick={previewAnki}>
          <Download size={16} /> Export for Anki
        </button>
        <button class="btn btn-ghost btn-sm w-full justify-start" type="button" disabled={exporting} onclick={() => exportDeck(TransferFormat.NATIVE_JSON)}>
          <Download size={16} /> Export Orin backup
        </button>
        <button class="btn btn-ghost btn-sm w-full justify-start text-error" type="button" onclick={() => { closeMenu(); ondelete(deck); }}>
          <Trash2 size={16} /> Move to trash
        </button>
      </div>
    </div>
  </div>
  <div class="min-w-0 flex-1 [overflow-wrap:anywhere]">
    {#if deck.pinned}<Pin class="mr-1 inline text-primary" size={15} aria-label="Pinned"/>{/if}
    <a class="text-lg font-semibold tracking-tight hover:text-primary" href="/decks/{deck.id}">{deck.name}</a>
    <p class="mt-1 line-clamp-2 text-sm text-base-content/65">
      {deck.cardCount} {deck.cardCount === 1 ? 'card' : 'cards'}{!compact && deck.description && deck.description !== 'Imported from external source' ? ' · ' + deck.description : ''}
    </p>
    {#if deck.topics || deck.newLimit>=0}
      <div class="mt-2 flex flex-wrap items-center gap-2 text-xs">
        {#each topics(deck.topics) as t}
          <span class="rounded-md px-2 py-0.5" style:background={'color-mix(in oklab,'+topicColor(t,colors)+' 15%,transparent)'}>{t}</span>
        {/each}
        {#if deck.newLimit>=0}<span class="text-base-content/65">{deck.newLimit} new/day</span>{/if}
      </div>
    {/if}
    {#if deck.cardCount && !deck.archived}
      <div class="mt-3 flex max-w-sm items-center gap-2 text-xs text-base-content/65" title="Mature cards have a review interval of at least 21 days">
        <progress class="progress progress-success h-1 min-w-0 flex-1" aria-label="Mature cards" value={deck.matureCount} max={deck.cardCount}></progress>
        {Math.round(100*deck.matureCount/deck.cardCount)}% mature
      </div>
    {/if}
    {#if exportError}<p role="alert" class="mt-1 text-sm text-error">{exportError}</p>{/if}
    {#if drafts.length}
      <a class="mt-2 inline-flex items-center gap-1.5 rounded-full bg-primary/10 px-2.5 py-1 text-xs font-semibold text-primary hover:underline"
        href="/agent?inbox={deck.id}{drafts.length === 1 ? '&job=' + drafts[0].id : ''}">
        <Inbox size={14} /> {pendingCount(drafts)} pending
      </a>
    {/if}
  </div>
  <div class="flex items-center gap-2">
    {#if deck.archived}
      <button class="btn btn-soft flex-1" disabled={saving} onclick={()=>organize(deck,'archive')}>Unarchive</button>
    {:else if deck.suspendedCount && deck.suspendedCount === deck.cardCount}
      <a class="btn btn-soft flex-1" href="/browse?deck={deck.id}&filter=suspended">All suspended</a>
      <a class="btn btn-ghost" href="/decks/{deck.id}">Manage</a>
    {:else if deck.cardCount}
      <a class="btn btn-soft btn-primary flex-1"
        href="/review?{deck.dueCount ? 'pick='+deck.id : 'deck='+deck.id+'&practice=1'}">
        {deck.dueCount ? 'Study' : 'Practice'} <ArrowRight size={16} />
      </a>
      <a class="btn btn-ghost" href="/decks/{deck.id}" aria-label="Manage {deck.name}">Manage</a>
    {:else}
      <a class="btn border-base-300 bg-base-100 flex-1" href="/decks/{deck.id}">Add first note <ArrowRight size={16} /></a>
    {/if}
  </div>
</article>
<dialog class="modal" bind:this={preview} aria-label="Anki export preview">
  <div class="modal-box space-y-4">
    <h2 class="text-xl font-semibold">Export {deck.name} to Anki</h2>
    <p>{summary}</p>
    <p class="text-sm">Basic, cloze and structured fields include supported images and audio. Custom scripts, advanced layouts and Orin voice settings may change. Listening uses Anki speech with a language code, otherwise a visible prompt.</p>
    <p class="text-sm">Schedules start fresh. Choose Orin backup to keep review history and settings.</p>
    <div class="modal-action flex-wrap gap-2">
      <button class="btn btn-ghost" onclick={()=>preview.close()}>Cancel</button>
      <button class="btn btn-soft" onclick={()=>{preview.close();void exportDeck(TransferFormat.NATIVE_JSON)}}>Orin backup</button>
      <button class="btn btn-primary" onclick={()=>{preview.close();void exportDeck(TransferFormat.ANKI_APKG)}}>Download Anki</button>
    </div>
  </div>
</dialog>
