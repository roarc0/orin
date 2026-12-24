<script lang="ts">
  import { tick, untrack } from 'svelte';
  import { clozeIds } from '#lib/cloze.ts';
  import ClozePrompt from './ClozePrompt.svelte';
  import Plus from '@lucide/svelte/icons/plus';

  let {
    onsubmit,
    adding = false,
    edit,
    oncancel,
  }: {
    onsubmit: (type: 'basic' | 'cloze', front: string, back: string) => Promise<void>;
    adding?: boolean;
    edit?: { front: string; back: string; cloze: boolean };
    oncancel?: () => void;
  } = $props();

  const prefix = $derived(edit ? 'card-edit' : 'new-card');
  let front = $state(untrack(() => edit?.front ?? ''));
  let back = $state(untrack(() => edit?.back ?? ''));
  let frontEl: HTMLTextAreaElement | null = $state(null);

  let error = $state('');
  let saved = $state('');
  const isCloze = $derived(edit?.cloze ?? front.includes('{{c'));
  const ids = $derived(isCloze ? clozeIds(front) : []);
  const canSubmit = $derived(front.trim() && (isCloze ? ids.length : back.trim()));

  function applyCloze() {
    if (!frontEl) return;
    saved = error = '';
    const start = frontEl.selectionStart;
    const end = frontEl.selectionEnd;
    const selectedText = front.substring(start, end);
    let nextIndex = 1;
    const matches = front.match(/\{\{c(\d+)::/g);
    if (matches) {
      const indices = matches.map(m => parseInt(m.match(/\d+/)![0], 10));
      nextIndex = Math.max(...indices) + 1;
    }
    const replacement = `{{c${nextIndex}::${selectedText}}}`;
    front = front.substring(0, start) + replacement + front.substring(end);
    setTimeout(() => {
      if (frontEl) {
        frontEl.focus();
        const cur = selectedText ? start + replacement.length : start + 4 + String(nextIndex).length;
        frontEl.setSelectionRange(cur, cur);
      }
    }, 0);
  }

  async function submit() {
    if (!canSubmit || adding) return;
    error = saved = '';
    try {
      await onsubmit(isCloze ? 'cloze' : 'basic', front.trim(), back.trim());
      if (edit) return;
      saved = ids.length > 1 ? ids.length + ' cards added' : 'Card added';
      front = back = '';
      await tick();
      frontEl?.focus({ preventScroll: true });
    } catch {
      error = 'Could not confirm the save. Your draft is still here.';
    }
  }
</script>

<form class={!edit ? 'surface p-4 md:p-5' : ''} oninput={() => saved = error = ''} onsubmit={(event) => { event.preventDefault(); void submit(); }}>
  <fieldset disabled={adding} class="grid gap-4 sm:grid-cols-2">
    <div class="grid gap-2">
      <div class="flex items-center justify-between">
        <label class="text-sm font-medium text-base-content/70" for="{prefix}-front">{isCloze ? 'Text' : 'Front'}</label>
        {#if !edit || isCloze}
          <button class="btn btn-xs btn-ghost text-primary" type="button" onclick={applyCloze} title="Wrap selection in cloze marker">
            <span class="font-mono font-bold mr-1">[...]</span> Add hidden part
          </button>
        {/if}
      </div>
      <textarea
        id="{prefix}-front"
        bind:this={frontEl}
        class="textarea textarea-bordered min-h-24 w-full resize-y"
        placeholder={isCloze ? "Question, prompt, or term (e.g. The capital of {{c1::France}} is Paris)" : "Question, prompt, or term"}
        bind:value={front}
      ></textarea>
    </div>
    <div class="grid gap-2">
      <label class="text-sm font-medium text-base-content/70" for="{prefix}-back">{isCloze ? 'Extra (optional)' : 'Back'}</label>
      <textarea
        id="{prefix}-back"
        class="textarea textarea-bordered min-h-24 w-full resize-y"
        placeholder={isCloze ? "Add context to show after reveal" : "Answer, explanation, or detail"}
        bind:value={back}
      ></textarea>
    </div>
  </fieldset>
  {#if ids.length}
    <div class="mt-4 space-y-2 rounded-xl bg-base-200 p-4 text-sm">
      <p class="font-semibold">Preview · {ids.length} {ids.length === 1 ? 'card' : 'cards'}</p>
      {#each ids as id}
        <p class="whitespace-pre-wrap [overflow-wrap:anywhere]"><ClozePrompt text={front} active={id} /></p>
      {/each}
    </div>
  {/if}
  <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
    <div class="text-sm" role="status">
      {#if error}
        <span class="text-error">{error}</span>
      {:else if isCloze && !ids.length}
        Complete each hidden part, for example {`{{c1::Rome}}`}.
      {:else if saved}
        <span class="font-semibold text-primary">{saved}</span>
      {:else if !edit || isCloze}
        <span class="text-base-content/65">{isCloze ? 'Use the same number to hide parts together.' : 'Select text to hide part of a sentence.'}</span>
      {/if}
    </div>
    <div class="ml-auto flex gap-2">
      {#if edit}<button class="btn btn-ghost" type="button" disabled={adding} onclick={oncancel}>Cancel</button>{/if}
      <button class="btn btn-primary" type="submit" disabled={adding || !canSubmit}>
        {#if edit}
          {adding ? 'Saving…' : 'Save'}
        {:else}
          <Plus size={18} /> {adding ? 'Adding' : 'Add note'}
        {/if}
      </button>
    </div>
  </div>
</form>
