<script lang="ts">
  import { plain } from '#lib/format.ts';
  import { goto, invalidateAll } from '$app/navigation';
  import Sparkles from '@lucide/svelte/icons/sparkles';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import NoteEditor from '#lib/components/NoteEditor.svelte';
  import Trash2 from '@lucide/svelte/icons/trash';
  import type { Note } from '$api/note/v1/note_pb.js';
  import { deckClient, noteClient } from '#lib/api/client.ts';
  import EditableText from '#lib/components/EditableText.svelte';
  import EmptyState from '#lib/components/EmptyState.svelte';
  import NoteComposer from '#lib/components/NoteComposer.svelte';
  import PasteNotes from '#lib/components/PasteNotes.svelte';
  import NotesTable from '#lib/components/NotesTable.svelte';
  import type { PageData } from './$types';

  const BASIC_TYPE_ID = 'basic0000000000000000001';
  const CLOZE_TYPE_ID = 'cloze0000000000000000001';

  let { data }: { data: PageData } = $props();
  let adding = $state(false);
  let refreshFailed = $state(false);
  let editingNote = $state<Note | null>(null);
  let deletingNote = $state<Note | null>(null);
  let saving = $state(false);

  let search = $state('');
  let flaggedOnly=$state(false);
  const term = $derived(search.trim().toLowerCase());
  const visibleNotes = $derived(data.notes.filter(note => (!flaggedOnly || note.flagged) &&
    (!term || Object.values(note.fields).some(value => plain(value).toLowerCase().includes(term)))
  ));

  async function refreshNotes(){
    refreshFailed=false;
    await invalidateAll().catch(()=>{refreshFailed=true});
  }

  async function addNote(type: 'basic' | 'cloze', front: string, back: string) {
    adding = true;
    try {
      await noteClient.createNote({
        deckId: data.deck?.id ?? '',
        cardTypeId: type === 'cloze' ? CLOZE_TYPE_ID : BASIC_TYPE_ID,
        fields: type === 'cloze' ? { text: front, back } : { front, back },
      });
      await refreshNotes();
    } finally {
      adding = false;
    }
  }

  async function deleteNote() {
    if (!deletingNote) return;
    saving = true;
    try {
      await noteClient.deleteNote({ id: deletingNote.id });
      deletingNote = null;
      await invalidateAll();
    } catch (e: unknown) {
      alert(e instanceof Error ? e.message : String(e));
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head>
  <title>{data.deck?.name ?? 'Deck'} | Orin</title>
</svelte:head>

<div class="space-y-5">
  <div>
    <button class="btn btn-ghost btn-sm" type="button" onclick={() => goto('/decks')}>
      <ArrowLeft size={16} />
      Decks
    </button>
  </div>

  <header class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
    <div class="min-w-0 max-w-3xl flex-1">
      <p class="text-xs font-semibold uppercase tracking-wide text-primary">Deck</p>
      <div class="mt-1">
        <EditableText
          value={data.deck?.name ?? 'Deck'}
          inputClass="text-3xl font-semibold md:text-4xl !p-0 !h-auto border-transparent focus:border-primary bg-transparent w-full"
          onsave={async (val) => {
            if (!data.deck) return;
            await deckClient.updateDeck({ id: data.deck.id, name: val, description: data.deck.description });
            await invalidateAll();
          }}
        />
      </div>
      <div class="mt-2">
        <EditableText
          value={data.deck?.description || ''}
          multiline={true}
          inputClass="text-sm md:text-base !p-0 !min-h-0 border-transparent focus:border-primary bg-transparent w-full resize-none"
          onsave={async (val) => {
            if (!data.deck) return;
            await deckClient.updateDeck({ id: data.deck.id, name: data.deck.name, description: val });
            await invalidateAll();
          }}
        />
      </div>
    </div>
    {#if data.deck}
      {#if data.notes.length}
        <a class="btn btn-soft btn-primary w-full md:w-auto" href="/agent?deck={data.deck.id}&audit=1">Audit deck</a>
      {/if}
      <a class="btn btn-soft w-full md:w-auto" href="/agent?deck={data.deck.id}"><Sparkles size={16}/> Improve with AI</a>
    {/if}
    {#if data.deck && data.deck.cardCount > data.deck.suspendedCount}
      <a class="btn btn-primary w-full md:w-auto" href="/review?deck={data.deck.id}{data.deck.dueCount ? '' : '&practice=1'}">
        {data.deck.dueCount ? 'Study ' + data.deck.dueCount + ' due' : 'Practice'}
      </a>
    {/if}
  </header>

  <p class="text-sm text-base-content/70">
    {data.notes.length} {data.notes.length === 1 ? 'note' : 'notes'} ·
    {data.deck?.cardCount} {data.deck?.cardCount === 1 ? 'card' : 'cards'} · {data.deck?.dueCount} due now
    {#if data.deck} · <a class="link" href="/browse?deck={data.deck.id}">Browse cards</a>{/if}
  </p>

  <section class="space-y-3">
    <div class="flex items-center justify-between gap-2">
      <h2 class="text-lg font-semibold">Add note</h2>
      {#if data.deck && !data.deck.archived}
        {#key data.deck.id}<PasteNotes deckId={data.deck.id} onsaved={refreshNotes}/>{/key}
      {/if}
    </div>
    {#if refreshFailed}
      <p role="alert">Saved. <button class="link" onclick={() => location.reload()}>Reload the list</button></p>
    {/if}
    {#key data.deck?.id}<NoteComposer onsubmit={addNote} {adding} />{/key}
  </section>

  <section class="space-y-3">
    <div class="flex flex-wrap items-center gap-3">
      <h2 class="mr-auto text-lg font-semibold">Notes</h2>
      {#if flaggedOnly || data.notes.some(n=>n.flagged)}
        <button class="btn btn-sm btn-soft aria-pressed:btn-primary" aria-pressed={flaggedOnly} onclick={()=>flaggedOnly=!flaggedOnly}>Flagged · {data.notes.filter(n=>n.flagged).length}</button>
      {/if}
      {#if data.notes.length}
        <input type="search" class="input input-sm w-48" placeholder="Search notes" aria-label="Search notes" bind:value={search} />
      {/if}
    </div>
    {#if data.notes.length === 0}
      <EmptyState
        icon="book"
        title="No notes yet"
        description="Add a note above. Orin will automatically generate flashcards for your reviews."
      />
    {:else if !visibleNotes.length}
      <p>No matching notes.</p>
    {:else}
      <NotesTable notes={visibleNotes} onedit={(note) => editingNote = note} ondelete={(note) => deletingNote = note} />
    {/if}
  </section>
</div>

{#if editingNote}
  <NoteEditor note={editingNote} notes={visibleNotes} onselect={n=>editingNote=n} oncancel={() => editingNote = null} onsaved={() => {
    editingNote = null;
    void refreshNotes();
  }} />
{/if}

{#if deletingNote}
  <div class="fixed inset-0 z-[100] grid place-items-center bg-neutral/50 p-4" role="dialog" aria-modal="true">
    <button class="absolute inset-0" type="button" aria-label="Close" onclick={() => deletingNote = null}></button>
    <div class="relative z-10 w-full max-w-lg rounded-box border border-base-300 bg-base-100 p-6 shadow-2xl">
      <h2 class="flex items-center gap-2 text-xl font-semibold text-error">
        <Trash2 size={20} />
        Delete note
      </h2>
      <p class="mt-3 text-sm leading-6 text-base-content/70">
        Delete this note? All generated flashcards associated with this note will also be permanently deleted.
      </p>
      <div class="mt-6 flex justify-end gap-2">
        <button class="btn btn-ghost" type="button" onclick={() => deletingNote = null}>Cancel</button>
        <button class="btn btn-error" type="button" disabled={saving} onclick={deleteNote}>Delete</button>
      </div>
    </div>
  </div>
{/if}
