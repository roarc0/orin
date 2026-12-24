<script lang="ts">
  import { goto, invalidateAll } from '$app/navigation';
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import { clozeIds } from '#lib/cloze.ts';
  import Pencil from '@lucide/svelte/icons/pencil';
  import Trash2 from '@lucide/svelte/icons/trash';
  import type { Note } from '$api/note/v1/note_pb.js';
  import { deckClient, noteClient } from '#lib/api/client.ts';
  import EditableText from '#lib/components/EditableText.svelte';
  import EmptyState from '#lib/components/EmptyState.svelte';
  import NoteComposer from '#lib/components/NoteComposer.svelte';
  import NotesTable from '#lib/components/NotesTable.svelte';
  import type { PageData } from './$types';

  const BASIC_TYPE_ID = 'basic0000000000000000001';
  const CLOZE_TYPE_ID = 'cloze0000000000000000001';

  let { data }: { data: PageData } = $props();
  let adding = $state(false);
  let refreshFailed = $state(false);
  let editingNote = $state<Note | null>(null);
  let deletingNote = $state<Note | null>(null);
  let editFront = $state('');
  let editBack = $state('');
  let editFrontEl: HTMLTextAreaElement | null = $state(null);
  let editCardType = $state<'basic' | 'cloze'>('basic');
  let saving = $state(false);

  let search = $state('');
  const term = $derived(search.trim().toLowerCase());
  const visibleNotes = $derived(!term ? data.notes : data.notes.filter(note =>
    Object.values(note.fields).some(value => value.toLowerCase().includes(term))
  ));
  const hasValidEditCloze = $derived(clozeIds(editFront).length > 0);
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
    adding = true;
    try {
      await noteClient.createNote({
        deckId: data.deck?.id ?? '',
        cardTypeId: type === 'cloze' ? CLOZE_TYPE_ID : BASIC_TYPE_ID,
        fields: type === 'cloze' ? { text: front, back } : { front, back },
      });
      refreshFailed = false;
      await invalidateAll().catch(() => { refreshFailed = true; });
    } finally {
      adding = false;
    }
  }

  let editFrontKey = $state('');
  let editBackKey = $state('');

  function startEdit(note: Note) {
    editingNote = note;
    editCardType = note.cardTypeId === CLOZE_TYPE_ID || note.cardTypeId === 'cloze' ? 'cloze' : 'basic';
    const f = note.fields;

    if (editCardType === 'cloze') {
      editFrontKey = ('text' in f && f['text']) ? 'text' : ('front' in f && f['front']) ? 'front' : ('field_1' in f && f['field_1']) ? 'field_1' : 'text';
    } else {
      editFrontKey = ('front' in f && f['front']) ? 'front' : ('field_1' in f && f['field_1']) ? 'field_1' : 'front';
    }
    editFront = f[editFrontKey] || '';

    editBackKey = ('back' in f && f['back']) ? 'back' : ('field_2' in f && f['field_2']) ? 'field_2' : 'back';
    editBack = f[editBackKey] || '';
  }

  async function saveNote() {
    if (!canSave || !editingNote) return;
    saving = true;
    try {
      const fields = { ...editingNote.fields };
      fields[editFrontKey] = editFront.trim();
      fields[editBackKey] = editBack.trim();

      fields[editCardType === 'cloze' ? 'text' : 'front'] = editFront.trim();
      fields.back = editBack.trim();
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
    {#if data.deck?.cardCount}
      <a class="btn btn-primary w-full md:w-auto" href="/review?deck={data.deck.id}{data.deck.dueCount ? '' : '&practice=1'}">
        {data.deck.dueCount ? 'Study ' + data.deck.dueCount + ' due' : 'Practice'}
      </a>
    {/if}
  </header>

  <p class="text-sm text-base-content/70">
    {data.notes.length} {data.notes.length === 1 ? 'note' : 'notes'} ·
    {data.deck?.cardCount} {data.deck?.cardCount === 1 ? 'card' : 'cards'} · {data.deck?.dueCount} due now
  </p>

  <section class="space-y-3">
    <h2 class="text-lg font-semibold">Add note</h2>
    {#if refreshFailed}
      <p role="alert">Saved. <button class="link" onclick={() => location.reload()}>Reload the list</button></p>
    {/if}
    {#key data.deck?.id}<NoteComposer onsubmit={addNote} {adding} />{/key}
  </section>

  <section class="space-y-3">
    <div class="flex items-center justify-between gap-3">
      <h2 class="text-lg font-semibold">Notes</h2>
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
      <NotesTable notes={visibleNotes} onedit={startEdit} ondelete={(note) => deletingNote = note} />
    {/if}
  </section>
</div>

{#if editingNote}
  <div class="fixed inset-0 z-[100] grid place-items-center bg-neutral/50 p-4" role="dialog" aria-modal="true">
    <button class="absolute inset-0" type="button" aria-label="Close" onclick={() => editingNote = null}></button>
    <div class="relative z-10 max-h-[90dvh] w-full overflow-y-auto max-w-2xl rounded-box border border-base-300 bg-base-100 p-6 shadow-2xl">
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
