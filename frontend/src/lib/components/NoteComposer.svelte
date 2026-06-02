<script lang="ts">
  import Plus from '@lucide/svelte/icons/plus';

  let {
    onsubmit,
    adding = false,
  }: {
    onsubmit: (type: 'basic' | 'cloze', front: string, back: string) => Promise<void> | void;
    adding?: boolean;
  } = $props();

  let front = $state('');
  let back = $state('');
  let frontEl: HTMLTextAreaElement | null = $state(null);

  const isCloze = $derived(/\{\{c\d+::/.test(front));
  const hasValidCloze = $derived(/\{\{c\d+::.+?\}\}/.test(front));
  
  const canSubmit = $derived(
    front.trim() !== '' &&
    (isCloze ? hasValidCloze : back.trim() !== '')
  );

  function applyCloze() {
    if (!frontEl) return;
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
    if (!canSubmit) return;
    await onsubmit(isCloze ? 'cloze' : 'basic', front.trim(), back.trim());
    front = '';
    back = '';
  }
</script>

<form class="surface p-4 md:p-5" onsubmit={(event) => { event.preventDefault(); void submit(); }}>
  <div class="grid gap-4 lg:grid-cols-2">
    <div class="grid gap-2">
      <div class="flex items-center justify-between">
        <label class="text-sm font-medium text-base-content/70" for="new-card-front">{isCloze ? 'Text' : 'Front'}</label>
        <button class="btn btn-xs btn-ghost text-primary" type="button" onclick={applyCloze} title="Wrap selection in cloze marker">
          <span class="font-mono font-bold mr-1">[...]</span> Add hidden part
        </button>
      </div>
      <textarea
        id="new-card-front"
        bind:this={frontEl}
        class="textarea textarea-bordered min-h-32 w-full resize-y"
        placeholder={isCloze ? "Question, prompt, or term (e.g. The capital of {{c1::France}} is Paris)" : "Question, prompt, or term"}
        bind:value={front}
      ></textarea>
    </div>
    <div class="grid gap-2">
      <label class="text-sm font-medium text-base-content/70" for="new-card-back">{isCloze ? 'Extra' : 'Back'}</label>
      <textarea
        id="new-card-back"
        class="textarea textarea-bordered min-h-32 w-full resize-y"
        placeholder={isCloze ? "Optional hints or additional info" : "Answer, explanation, or detail"}
        disabled={isCloze}
        bind:value={back}
      ></textarea>
    </div>
  </div>
  <div class="mt-4 flex items-center justify-between">
    <div class="text-sm text-error/80">
      {#if isCloze && front.trim() && !hasValidCloze}
        Please add at least one cloze marker (e.g. {`{{c1::text}}`})
      {/if}
    </div>
    <button class="btn btn-primary" type="submit" disabled={adding || !canSubmit}>
      <Plus size={18} />
      {adding ? 'Adding' : 'Add note'}
    </button>
  </div>
</form>
