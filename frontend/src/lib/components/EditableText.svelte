<script lang="ts">
  import {notify} from '#lib/notice.svelte.ts';
  import Pencil from '@lucide/svelte/icons/pencil';
  import { fade } from 'svelte/transition';

  let {
    value,
    multiline = false,
    inputClass = '',
    onsave
  }: {
    value: string;
    multiline?: boolean;
    inputClass?: string;
    onsave: (val: string) => Promise<void> | void;
  } = $props();

  let editing = $state(false);
  let editValue = $state('');
  let error = $state('');
  let saving = $state(false);

  function focusField(field: HTMLElement) {
    field.focus();
  }

  function startEdit() {
    if(saving)return;
    error = '';
    editValue = value;
    editing = true;
  }

  function cancelEdit() {
    editing = false;
  }

  async function save() {
    if (!editing || saving) return;
    if (editValue.trim() === value) {
      editing = false;
      return;
    }
    if (!multiline && !editValue.trim()) return cancelEdit();

    saving = true;editing=false;
    try {
      await onsave(editValue.trim());notify("Changes saved");
      editing = false;
    } catch (e: unknown) {
      editing=true;notify('Save failed. Your draft is still here.',true);
      error = 'Could not save. ' + (e instanceof Error ? e.message : String(e));
    } finally {
      saving = false;
    }
  }

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === 'Escape') cancelEdit();
    if (e.key === 'Enter' && !multiline && !e.shiftKey) {
      e.preventDefault();
      save();
    }
  }

</script>

<div class="group font-sans tracking-normal text-base-content w-full relative">
  {#if editing}
    <div in:fade={{ duration: 100, delay: 100 }} out:fade={{ duration: 100 }} class="flex-1 relative w-full">
      {#if multiline}
        <textarea
          class="w-full bg-transparent outline-none border-b border-base-content/30 focus:border-primary p-0 {inputClass}"
          bind:value={editValue}
          onkeydown={onKeyDown}
          onblur={save}
          disabled={saving}
          {@attach focusField}
        ></textarea>
      {:else}
        <input
          class="w-full bg-transparent outline-none border-b border-base-content/30 focus:border-primary p-0 {inputClass}"
          bind:value={editValue}
          onkeydown={onKeyDown}
          onblur={save}
          disabled={saving}
          {@attach focusField}
        />
      {/if}
      {#if error}<p role="alert" class="mt-1 text-sm text-error">{error}</p>{/if}
      {#if saving}
        <div class="absolute right-0 top-1 p-1 text-base-content/60">
          <span class="loading loading-spinner loading-xs"></span>
        </div>
      {/if}
    </div>
  {:else}
    <div in:fade={{ duration: 100, delay: 100 }} out:fade={{ duration: 100 }} class="inline-flex items-start max-w-full">
      <div class="cursor-text p-0 {inputClass.replace(/\bw-full\b/g, '')}" onclick={startEdit} onkeydown={(e) => e.key === 'Enter' && startEdit()} role="button" tabindex="0">
        {#if saving}<span aria-busy="true" class="opacity-70">{editValue}</span>
        {:else if value}
          <span class="whitespace-pre-wrap [overflow-wrap:anywhere]">{value}</span>
        {:else}
          <span class="italic text-base-content/60">Add a description</span>
        {/if}
      </div>
      <button
        class="mt-1 ml-2 p-1 text-base-content/60 transition-colors hover:text-primary focus:text-primary opacity-0 group-hover:opacity-100 focus-within:opacity-100"
        type="button"
        onclick={startEdit}
        aria-label="Edit"
      >
        <Pencil size={18} />
      </button>
    </div>
  {/if}
</div>