<script lang="ts">
  import { goto, invalidateAll } from '$app/navigation';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
import BookOpen from '@lucide/svelte/icons/book-open';
import Plus from '@lucide/svelte/icons/plus';
import Pencil from '@lucide/svelte/icons/pencil';
import Trash2 from '@lucide/svelte/icons/trash-2';
  import type { Note } from '$api/note/v1/note_pb.js';
  import { deckClient, noteClient } from '$lib/api/client';
  import EditableText from '$lib/components/EditableText.svelte';
  import EmptyState from '$lib/components/EmptyState.svelte';
  import NoteComposer from '$lib/components/NoteComposer.svelte';
  import NotesTable from '$lib/components/NotesTable.svelte';
  import StatTile from '$lib/components/StatTile.svelte';
  import type { PageData } from './$types';

  const BASIC_TYPE_ID = 'basic0000000000000000001';
  const CLOZE_TYPE_ID = 'cloze0000000000000000001';

  let { data }: { data: PageData } = $props();
  let adding = $state(false);
  let editingNote = $state<Note | null>(null);
  let deletingNote = $state<Note | null>(null);
  let editFront = $state('');
  let editBack = $state('');
  let editFrontEl: HTMLTextAreaElement | null = $state(null);
  let editCardType = $state<'basic' | 'cloze'>('basic');
  let saving = $state(false);

  const hasValidEditCloze = $derived(/\{\{c\d+::.+?\}\}/.test(editFront));
  const canSave = $derived(
    editingNote &&
    editFront.trim() !== '' &&
    (editCardType === 'basic' ? editBack.trim() !== '' : hasValidEditCloze)
  );

  function applyEditCloze() {
    if (!editFrontEl) return;
    const start = editFrontEl.selectionStart;
    const end = editFrontEl.selectionEnd;
    const selectedText = editFront.substring(start, end);
    let nextIndex = 1;
    const matches = editFront.match(/\{\{c(\d+)::/g);
    if (matches) {
      const indices = matches.map(m => parseInt(m.match(/\d+/)![0], 10));
      nextIndex = Math.max(...indices) + 1;
    }
    const replacement = `{{c${nextIndex}::${selectedText}}}`;
    editFront = editFront.substring(0, start) + replacement + editFront.substring(end);
    setTimeout(() => {
      if (editFrontEl) {
        editFrontEl.focus();
        const cur = selectedText ? start + replacement.length : start + 4 + String(nextIndex).length;
        editFrontEl.setSelectionRange(cur, cur);
      }
    }, 0);
  }

  async function addNote(type: 'basic' | 'cloze', front: string, back: string) {
    if (!front.trim() || !back.trim()) return;
    adding = true;
    try {
      await noteClient.createNote({
        deckId: data.deck?.id ?? '',
        cardTypeId: type === 'cloze' ? CLOZE_TYPE_ID : BASIC_TYPE_ID,
        fields: type === 'cloze' ? { text: front, back } : { front, back },
      });
      await invalidateAll();
    } catch (e: unknown) {
      alert(e instanceof Error ? e.message : String(e));
    } finally {
      adding = false;
    }
  }

  function startEdit(note: Note) {
    editingNote = note;
    editCardType = note.cardTypeId === CLOZE_TYPE_ID ? 'cloze' : 'basic';
    editFront = note.fields[editCardType === 'cloze' ? 'text' : 'front'] ?? '';
    editBack = note.fields['back'] ?? '';
  }

  async function saveNote() {
    if (!canSave || !editingNote) return;
    saving = true;
    try {
      const fields = editCardType === 'cloze' ? { text: editFront.trim(), back: editBack.trim() } : { front: editFront.trim(), back: editBack.trim() };
      await noteClient.updateNote({ id: editingNote.id, fields });
      editingNote = null;
      await invalidateAll();
    } catch (e: unknown) {
      alert(e instanceof Error ? e.message : String(e));
    } finally {
      saving = false;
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

<div class="space-y-6">
  <div>
    <button class="btn btn-ghost btn-sm" type="button" onclick={() => goto('/decks')}>
      <ArrowLeft size={16} />
      Decks
    </button>
  </div>

  <header class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
    <div class="max-w-3xl w-full">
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
  </header>

  <section class="grid gap-4 md:grid-cols-3">
    <StatTile label="Notes" value={data.notes.length} icon="book-open" />
    <StatTile label="Flashcards" value={data.deck?.cardCount ?? data.notes.length} icon="layers" tone="secondary" />
    <StatTile label="Due now" value={data.deck?.dueCount ?? 0} icon="clock" tone="accent" />
  </section>

  <section class="space-y-3">
    <h2 class="text-lg font-semibold">Add note</h2>
    <NoteComposer onsubmit={addNote} {adding} />
  </section>

  <section class="space-y-3">
    <div class="flex items-center justify-between gap-3">
      <h2 class="text-lg font-semibold">Notes</h2>
      <span class="badge badge-neutral badge-outline">{data.notes.length}</span>
    </div>
    {#if data.notes.length === 0}
      <EmptyState
        icon="book-open"
        title="No notes yet"
        description="Add a note above. Orin will automatically generate flashcards for your reviews."
      />
    {:else}
      <NotesTable notes={data.notes} onedit={startEdit} ondelete={(note) => deletingNote = note} />
    {/if}
  </section>
</div>

{#if editingNote}
  <div class="fixed inset-0 z-[100] grid place-items-center bg-neutral/50 p-4" role="dialog" aria-modal="true">
    <button class="absolute inset-0" type="button" aria-label="Close" onclick={() => editingNote = null}></button>
    <div class="relative z-10 w-full max-w-2xl rounded-box border border-base-300 bg-base-100 p-6 shadow-2xl">
      <h2 class="flex items-center gap-2 text-xl font-semibold">
        <Pencil size={20} />
        Edit note
      </h2>
      <div class="mt-5 grid gap-4 md:grid-cols-2">
        <div class="grid gap-2">
          <div class="flex items-center justify-between">
            <label class="text-sm font-medium text-base-content/70" for="card-edit-front">{editCardType === 'cloze' ? 'Text' : 'Front'}</label>
            {#if editCardType === 'cloze'}
              <button class="btn btn-xs btn-ghost text-primary" type="button" onclick={applyEditCloze} title="Wrap selection in cloze marker">
                <span class="font-mono font-bold mr-1">[...]</span> Add hidden part
              </button>
            {/if}
          </div>
          <textarea
            id="card-edit-front"
            bind:this={editFrontEl}
            class="textarea textarea-bordered min-h-36 w-full resize-y"
            bind:value={editFront}
          ></textarea>
        </div>
        <div class="grid gap-2">
          <label class="text-sm font-medium text-base-content/70" for="card-edit-back">{editCardType === 'cloze' ? 'Extra' : 'Back'}</label>
          <textarea
            id="card-edit-back"
            class="textarea textarea-bordered min-h-36 w-full resize-y"
            disabled={editCardType === 'cloze'}
            bind:value={editBack}
          ></textarea>
        </div>
      </div>
      <div class="mt-6 flex items-center justify-between">
        <div class="text-sm text-error/80">
          {#if editCardType === 'cloze' && editFront.trim() && !hasValidEditCloze}
            Please add at least one cloze marker (e.g. {`{{c1::text}}`})
          {/if}
        </div>
        <div class="flex gap-2">
          <button class="btn btn-ghost" type="button" onclick={() => editingNote = null}>Cancel</button>
          <button class="btn btn-primary" type="button" disabled={saving || !canSave} onclick={saveNote}>Save</button>
        </div>
      </div>
    </div>
  </div>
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
