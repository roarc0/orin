<script lang="ts">
  import Pencil from '@lucide/svelte/icons/pencil';

  let {
    value,
    multiline = false,
    inputClass = '',
    allowEmpty = false,
    onsave
  }: {
    value: string;
    multiline?: boolean;
    inputClass?: string;
    allowEmpty?: boolean;
    onsave: (val: string) => Promise<void> | void;
  } = $props();

  let editing = $state(false);
  let editValue = $state(value);
  let saving = $state(false);
  let el: HTMLElement | null = $state(null);

  function handleFocus() {
    if (!editing) {
      editValue = value;
      editing = true;
    }
  }

  function startEditViaIcon(e: MouseEvent) {
    if (editing) return;
    e.preventDefault();
    editValue = value;
    editing = true;
    setTimeout(() => {
      if (el) {
        el.focus();
        // place caret at end
        const selection = window.getSelection();
        const range = document.createRange();
        range.selectNodeContents(el);
        range.collapse(false);
        selection?.removeAllRanges();
        selection?.addRange(range);
      }
    }, 0);
  }

  async function save() {
    editing = false;
    if (editValue.trim() === value) {
      return;
    }
    if (!allowEmpty && !editValue.trim()) {
      editValue = value; // revert
      return;
    }

    saving = true;
    try {
      await onsave(editValue.trim());
      value = editValue.trim();
    } catch (e: unknown) {
      alert(e instanceof Error ? e.message : String(e));
      editValue = value; // revert on error
    } finally {
      saving = false;
    }
  }

  function onKeyDown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault();
      editValue = value; // restore
      editing = false;
      el?.blur();
    }
    if (e.key === 'Enter' && !multiline && !e.shiftKey) {
      e.preventDefault();
      el?.blur(); // this triggers save()
    }
  }

  // Update editValue if the external value changes while not editing
  $effect(() => {
    if (!editing && !saving) {
      editValue = value;
    }
  });
</script>

<span class="group relative inline-flex max-w-full items-baseline gap-2 align-top">
  <span
    bind:this={el}
    class="inline-block min-w-[1ch] whitespace-pre-wrap break-words outline-none transition-colors border-b-2 border-transparent {editing ? 'border-primary border-dashed cursor-text' : 'group-hover:border-base-content/30 group-hover:border-dashed cursor-pointer'} {inputClass} {saving ? 'opacity-50 pointer-events-none' : ''}"
    contenteditable="true"
    bind:textContent={editValue}
    onkeydown={onKeyDown}
    onblur={save}
    onfocus={handleFocus}
    role="textbox"
    tabindex="0"
    spellcheck="false"
  ></span>
  {#if !editing && !saving}
    <button
      type="button"
      class="btn btn-circle btn-ghost btn-xs opacity-0 transition-opacity group-hover:opacity-100 focus:opacity-100"
      aria-label="Edit"
      onclick={startEditViaIcon}
    >
      <Pencil size={14} />
    </button>
  {/if}
  {#if saving}
    <span class="loading loading-spinner loading-xs text-primary"></span>
  {/if}
</span>

