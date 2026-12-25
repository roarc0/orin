<script lang="ts">
  import NoteDrawer from './NoteDrawer.svelte';
  import type { Note } from '$api/note/v1/note_pb.js';
  import { noteClient } from '#lib/api/client.ts';
  import NoteComposer from './NoteComposer.svelte';

  let { note, oncancel, onsaved, notes, onselect, active }: {
    note: Note;
    notes?: Note[];
    onselect?:(note:Note)=>void;
    active?:number;
    oncancel: () => void;
    onsaved: (note: Note) => void;
  } = $props();

  let dirty=$state(false);
  const index=$derived(notes?.findIndex(n=>n.id===note.id)??0);
  let saving = $state(false);
  const cloze = $derived(note.cardTypeId === 'cloze' || note.cardTypeId === 'cloze0000000000000000001');
  const f = $derived(note.fields);
  const frontKey = $derived(cloze && f.text ? 'text' : f.front ? 'front' : f.field_1 ? 'field_1' : cloze ? 'text' : 'front');
  const backKey = $derived(!f.back && f.field_2 ? 'field_2' : 'back');

  async function save(type: 'basic' | 'cloze', front: string, back: string, extra:Record<string,string>) {
    // Keep imported fields in sync with the canonical fields used during review.
    const fields: Record<string, string> = { ...f, ...extra, [type === 'cloze' ? 'text' : 'front']: front, back };
    if (f.field_1 === f[frontKey] && 'field_1' in f) fields.field_1 = front;
    if (f.field_2 === f[backKey] && 'field_2' in f) fields.field_2 = back;
    if (frontKey === 'front') fields.front = front;
    saving = true;
    try {
      await noteClient.updateNote({ id: note.id, revision:note.revision, fields });
      onsaved({ ...note, fields, flagged: false });
    } finally {
      saving = false;
    }
  }
</script>

<NoteDrawer {index} count={notes?.length} {saving} {dirty} {oncancel}
  onmove={i=>{if(notes?.[i]) onselect?.(notes[i])}}>
  {#if note.flagged}<p class="text-sm text-base-content/70">Saving this note clears its flag.</p>{/if}
  {#key note.id}
    <NoteComposer edit={{ cloze, fields:f, front: f[frontKey], back: f[backKey] }}
      bind:dirty {active} adding={saving} onsubmit={save} {oncancel} />
  {/key}
</NoteDrawer>
