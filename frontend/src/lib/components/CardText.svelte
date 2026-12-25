<script lang="ts">
  import { formatted, rich, fieldHTML } from '#lib/format.ts';
  let { text }: { text: string } = $props();
  function render(el:HTMLElement) {
    const source = text;
    el.innerHTML = fieldHTML(source);
    if (!/\\[(\[]/.test(source)) return;
    let active = true;
    void Promise.all([import('katex/contrib/auto-render'),import('katex/dist/katex.min.css')]).then(([math]) => {
      if (active) math.default(el,{trust:false,throwOnError:false,maxSize:20,maxExpand:500,
        delimiters:[{left:'\\(',right:'\\)',display:false},{left:'\\[',right:'\\]',display:true}]});
    }).catch(() => { /* Keep readable Anki notation if the renderer is unavailable. */ });
    return () => {active=false;};
  }
</script>

{#if rich(text)}<span class="rich-field" {@attach render}></span>{:else}{#each formatted(text) as run}<span class={{'font-bold':run.bold,italic:run.italic}} style:color={run.color ? 'color-mix(in oklab, '+run.color+' 70%, var(--color-base-content))' : undefined}>{run.text}</span>{/each}{/if}
