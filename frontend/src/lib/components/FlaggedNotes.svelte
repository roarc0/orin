<script lang="ts">
  import CardText from '#lib/components/CardText.svelte';
  import { onMount } from 'svelte';
  import { invalidateAll } from '$app/navigation';
  import Flag from '@lucide/svelte/icons/flag';
  import type { Deck } from '$api/deck/v1/deck_pb.js';
  import type { Note } from '$api/note/v1/note_pb.js';
  import { noteClient } from '#lib/api/client.ts';
  import ClozePrompt from './ClozePrompt.svelte';
  import CardTutor from './CardTutor.svelte';
  import NoteEditor from './NoteEditor.svelte';

  let { decks, deckId, onresolved, onrefresh }: {
    decks: Deck[];
    deckId?: string;
    onrefresh?: () => void;
    onresolved?: (note: Note) => void;
  } = $props();

  let notes = $state.raw<Note[]>([]);
  let editing = $state.raw<Note | null>(null);
  let busy = $state(false);
  let error = $state('');
  let message = $state('');

  async function load() {
    error = '';
    try {
      notes = (await noteClient.listNotes({ deckId, flaggedOnly: true })).notes;
    } catch {
      error = 'Could not load flagged notes.';
    }
  }

  onMount(() => { void load(); });

  function resolve(note: Note) {
    notes = notes.filter(n => n.id !== note.id);
    error = '';
    message = editing ? 'Note saved and flag cleared.' : 'Flag cleared.';
    onresolved?.(note);
    if (editing && note.cardTypeId === 'cloze') {
      void invalidateAll().then(onrefresh).catch(() => { error = 'Saved. Could not refresh deck counts.'; });
    }
    editing = null;
  }

  // Repeated misses suspend and flag a note. Editing or unflagging brings it back.
  const paused = (n: Note) => n.suspended && n.lapses >= 8;

  function rescued(id: string) {
    notes = notes.filter(n => n.id !== id);
    message = 'Card updated and back in your reviews.';
  }

  async function unflag(note: Note) {
    busy = true;
    try {
      await noteClient.setNoteFlag({ id: note.id, flagged: false });
      resolve(note);
    } catch {
      error = 'Could not clear the flag. Try again.';
    } finally {
      busy = false;
    }
  }
</script>

{#if notes.length || error || message}
  <section class="mt-6 space-y-3" aria-label="Flagged notes">
    {#if notes.length}
      <h2 class="flex items-center gap-2 text-lg font-semibold">
        <Flag size={18} class="text-primary" /> Flagged for editing ({notes.length})
      </h2>
      <ul class="surface divide-y divide-base-300">
        {#each notes as note (note.id)}
          {const f = $derived(note.fields)}
          <li class="flex flex-wrap items-center gap-2 p-3 sm:p-4">
            <div class="min-w-0 flex-1 basis-48">
              {#if !deckId}<p class="truncate text-sm text-base-content/65">{decks.find(d => d.id === note.deckId)?.name}</p>{/if}
              <p class="line-clamp-2 font-medium [overflow-wrap:anywhere]">
                {#if note.cardTypeId === 'cloze'}
                  <ClozePrompt text={f.text || f.front || f.field_1 || ''} revealed />
                {:else}
                  <CardText text={f.front || f.field_1 || f.text || ""}/>
                {/if}
              </p>
              {#if paused(note)}<p class="mt-1 text-xs text-base-content/70">Paused after {note.lapses} misses. A clearer version may help.</p>{/if}
            </div>
            {#if paused(note)}<CardTutor card={{id:note.hardestCardId,fields:note.fields,cardType:note.cardTypeId}} lapses={note.lapses} onedit={rescued}/>{/if}
            <button class="btn btn-soft btn-primary btn-sm" disabled={busy} onclick={() => editing = note}>Edit</button>
            <button class="btn btn-ghost btn-sm" disabled={busy} onclick={() => unflag(note)}>{paused(note) ? 'Resume' : 'Unflag'}</button>
          </li>
        {/each}
      </ul>
    {/if}
    {#if error}
      <p class="text-error" role="alert">{error}
        {#if !notes.length}<button class="link" onclick={load}>Retry</button>{/if}
      </p>
    {:else if message}
      <p class="text-sm text-primary" role="status">{message}</p>
    {/if}
  </section>
{/if}

{#if editing}
  <NoteEditor note={editing} {notes} onselect={n=>editing=n} oncancel={() => editing = null} onsaved={resolve} />
{/if}
