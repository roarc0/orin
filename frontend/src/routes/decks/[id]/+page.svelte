<script lang="ts">
  import { goto, invalidateAll } from '$app/navigation';
  import { ArrowLeft, BookOpen, Clock3, Pencil, Trash2 } from '@lucide/svelte';
  import type { Note } from '$api/note/v1/note_pb.js';
  import { noteClient } from '$lib/api/client';
  import EmptyState from '$lib/components/EmptyState.svelte';
  import NoteComposer from '$lib/components/NoteComposer.svelte';
  import NotesTable from '$lib/components/NotesTable.svelte';
  import PageHeader from '$lib/components/PageHeader.svelte';
  import StatTile from '$lib/components/StatTile.svelte';
  import type { PageData } from './$types';

  const BASIC_TYPE_ID = 'basic0000000000000000001';

  let { data }: { data: PageData } = $props();
  let adding = $state(false);
  let editingNote = $state<Note | null>(null);
  let deletingNote = $state<Note | null>(null);
  let editFront = $state('');
  let editBack = $state('');
  let saving = $state(false);

  async function addNote(front: string, back: string) {
    if (!front.trim() || !back.trim()) return;
    adding = true;
    try {
      await noteClient.createNote({
        deckId: data.deck?.id ?? '',
        cardTypeId: BASIC_TYPE_ID,
        fields: { front: front.trim(), back: back.trim() },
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
    editFront = note.fields['front'] ?? '';
    editBack = note.fields['back'] ?? '';
  }

  async function saveNote() {
    if (!editingNote || !editFront.trim() || !editBack.trim()) return;
    saving = true;
    try {
      await noteClient.updateNote({ id: editingNote.id, fields: { front: editFront.trim(), back: editBack.trim() } });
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

  <PageHeader
    eyebrow="Deck"
    title={data.deck?.name ?? 'Deck'}
    description={data.deck?.description || 'Add basic front/back cards and keep the deck ready for reviews.'}
  >
    {#snippet actions()}
      <a class="btn btn-primary" href="/review?deck={data.deck?.id ?? ''}">
        <Clock3 size={18} />
        Study due
      </a>
    {/snippet}
  </PageHeader>

  <section class="grid gap-4 md:grid-cols-3">
    <StatTile label="Cards" value={data.notes.length} icon="book" />
    <StatTile label="Reported total" value={data.deck?.cardCount ?? data.notes.length} icon="book" tone="secondary" />
    <StatTile label="Due now" value={data.deck?.dueCount ?? 0} icon="clock" tone="accent" />
  </section>

  <section class="space-y-3">
    <h2 class="text-lg font-semibold">Add card</h2>
    <NoteComposer onsubmit={addNote} {adding} />
  </section>

  <section class="space-y-3">
    <div class="flex items-center justify-between gap-3">
      <h2 class="text-lg font-semibold">Cards</h2>
      <span class="badge badge-neutral badge-outline">{data.notes.length}</span>
    </div>
    {#if data.notes.length === 0}
      <EmptyState
        icon="book"
        title="No cards yet"
        description="Add a front and back pair above. Orin will use the existing basic card type until richer templates are available."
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
        Edit card
      </h2>
      <div class="mt-5 grid gap-4 md:grid-cols-2">
        <div class="grid gap-2">
          <label class="text-sm font-medium text-base-content/70" for="card-edit-front">Front</label>
          <textarea
            id="card-edit-front"
            class="textarea textarea-bordered min-h-36 w-full resize-y"
            bind:value={editFront}
          ></textarea>
        </div>
        <div class="grid gap-2">
          <label class="text-sm font-medium text-base-content/70" for="card-edit-back">Back</label>
          <textarea
            id="card-edit-back"
            class="textarea textarea-bordered min-h-36 w-full resize-y"
            bind:value={editBack}
          ></textarea>
        </div>
      </div>
      <div class="mt-6 flex justify-end gap-2">
        <button class="btn btn-ghost" type="button" onclick={() => editingNote = null}>Cancel</button>
        <button class="btn btn-primary" type="button" disabled={saving || !editFront.trim() || !editBack.trim()} onclick={saveNote}>Save</button>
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
        Delete card
      </h2>
      <p class="mt-3 text-sm leading-6 text-base-content/70">
        Delete this card? The note delete API will be called for the current card.
      </p>
      <div class="mt-6 flex justify-end gap-2">
        <button class="btn btn-ghost" type="button" onclick={() => deletingNote = null}>Cancel</button>
        <button class="btn btn-error" type="button" disabled={saving} onclick={deleteNote}>Delete</button>
      </div>
    </div>
  </div>
{/if}
