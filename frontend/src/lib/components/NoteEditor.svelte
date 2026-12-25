<script lang="ts">
  import { onMount } from 'svelte';
  import type { Note } from '$api/note/v1/note_pb.js';
  import { noteClient } from '#lib/api/client.ts';
  import NoteComposer from './NoteComposer.svelte';

  let { note, oncancel, onsaved }: {
    note: Note;
    oncancel: () => void;
    onsaved: (note: Note) => void;
  } = $props();

  let dialog: HTMLDialogElement;
  let saving = $state(false);
  const cloze = $derived(note.cardTypeId === 'cloze' || note.cardTypeId === 'cloze0000000000000000001');
  const f = $derived(note.fields);
  const frontKey = $derived(cloze && f.text ? 'text' : f.front ? 'front' : f.field_1 ? 'field_1' : cloze ? 'text' : 'front');
  const backKey = $derived(!f.back && f.field_2 ? 'field_2' : 'back');

  onMount(() => {
    dialog.showModal();
    dialog.querySelector<HTMLElement>('[contenteditable]')?.focus();
  });

  async function save(type: 'basic' | 'cloze', front: string, back: string) {
    // Keep imported fields in sync with the canonical fields used during review.
    const fields: Record<string, string> = { ...f, [type === 'cloze' ? 'text' : 'front']: front, back };
    if (f.field_1 === f[frontKey] && 'field_1' in f) fields.field_1 = front;
    if (f.field_2 === f[backKey] && 'field_2' in f) fields.field_2 = back;
    if (frontKey === 'front') fields.front = front;
    saving = true;
    try {
      await noteClient.updateNote({ id: note.id, fields });
      dialog.close();
      onsaved({ ...note, fields, flagged: false });
    } finally {
      saving = false;
    }
  }
</script>

<dialog bind:this={dialog} aria-labelledby="edit-title" class="modal"
  oncancel={(event) => { if (saving) event.preventDefault(); else oncancel(); }}>
  <div class="modal-box max-w-2xl">
    <h2 id="edit-title" class="mb-4 text-xl font-semibold">Edit note</h2>
    <NoteComposer edit={{ cloze, front: f[frontKey], back: f[backKey] }}
      adding={saving} onsubmit={save} {oncancel} />
  </div>
</dialog>
