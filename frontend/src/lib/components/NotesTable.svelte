<script lang="ts">
  import {layoutOf,directions} from '#lib/templates.ts';
  import CardText from '#lib/components/CardText.svelte';
  import ClozePrompt from './ClozePrompt.svelte';
  import Pencil from '@lucide/svelte/icons/pencil';
  import Trash2 from '@lucide/svelte/icons/trash';
  import type { Note } from '$api/note/v1/note_pb.js';

  let {
    notes,
    saving,
    onedit,
    ondelete,
  }: {
    notes: Note[];
    saving: boolean;
    onedit: (note: Note) => void;
    ondelete: (note: Note) => void;
  } = $props();
</script>

<div class="surface overflow-hidden">
  <div class="overflow-x-auto">
    <table class="table">
      <thead>
        <tr>
          <th class="w-[45%]">Front</th>
          <th>Back</th>
          <th class="w-24 text-right">Actions</th>
        </tr>
      </thead>
      <tbody>
        {#each notes as note}
          {const f = $derived(note.fields)}
          {const layout=$derived(layoutOf(f.orin_layout))}
          {const cloze = $derived(note.cardTypeId === 'cloze')}
          {const front = $derived((cloze && f.text) || f['front'] || f['text'] || f['field_1'] || Object.entries(f).find(([k, v]) => k !== 'anki_guid' && v.trim())?.[1] || '-')}
          {const back = $derived(cloze ? f.back || f.field_2 || '' : f['back'] || f['field_2'] || Object.entries(f).filter(([k, v]) => k !== 'anki_guid' && v.trim())[1]?.[1] || '-')}
          <tr class="hover">
            <td class="align-top">
              {#if layout}<p class="mb-1 text-xs font-medium text-primary">{layout.name} · {directions(layout).join(' · ')}</p>{/if}
              <div dir="auto" class="max-w-xl whitespace-pre-wrap font-medium [overflow-wrap:anywhere]">{#if cloze}<ClozePrompt text={front} revealed />{:else}<CardText text={front}/>{/if}</div>
            </td>
            <td class="align-top">
              <div dir="auto" class="max-w-xl whitespace-pre-wrap text-base-content/70"><CardText text={back}/></div>
            </td>
            <td>
              <div class="flex justify-end gap-1">
                <button class="btn btn-ghost btn-sm btn-square" type="button" aria-label="Edit note" onclick={() => onedit(note)}>
                  <Pencil size={16} />
                </button>
                <button class="btn btn-ghost btn-sm btn-square text-error" type="button" disabled={saving} aria-label="Move note to trash" onclick={() => ondelete(note)}>
                  <Trash2 size={16} />
                </button>
              </div>
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
</div>
