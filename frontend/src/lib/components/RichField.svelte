<script lang="ts">
  import { fieldHTML } from '#lib/format.ts';
  import { serialize, picture } from '#lib/editor.ts';
  import { clozeIds } from '#lib/cloze.ts';
  import List from '@lucide/svelte/icons/list';
  import Table from '@lucide/svelte/icons/table';
  import Image from '@lucide/svelte/icons/image';
  import Sigma from '@lucide/svelte/icons/sigma';

  let {value=$bindable(),side,label,placeholder,disabled,cloze=false,uploading=$bindable(false)}:{
    value:string;side:string;label:string;placeholder:string;disabled:boolean;cloze?:boolean;uploading?:boolean
  }=$props();
  let el:HTMLDivElement;
  let input:HTMLInputElement;
  let error=$state('');
  let math=$state(false);
  let formula=$state('');
  let selection:Range|undefined;
  let last:string|undefined;

  $effect(()=>{
    if (value!==last) {
      el.innerHTML=fieldHTML(value);
      selection=undefined;
      last=value;
    }
  });

  export function focus() { el.focus({preventScroll:true}); }
  function remember() {
    const s=window.getSelection();
    if (s?.rangeCount && el.contains(s.getRangeAt(0).commonAncestorContainer)) selection=s.getRangeAt(0).cloneRange();
  }
  function update() {
    value=last=serialize(el);
    remember();
  }
  function command(name:string,arg='') {
    if (disabled) return;
    remember();
    const range=selection;
    focus();
    if (range && el.contains(range.commonAncestorContainer)) {
      const s=window.getSelection()!;
      s.removeAllRanges();
      s.addRange(range);
    }
    document.execCommand(name,false,arg);
    update();
  }
  function hide() {
    remember();
    const n=Math.max(0,...clozeIds(value))+1;
    const text=selection ? serialize(selection.cloneContents()) : '';
    command('insertHTML',fieldHTML('{{c'+n+'::'+text+'}}'));
    if (!text) {
      const s=window.getSelection();
      s?.modify('move','backward','character');
      s?.modify('move','backward','character');
      remember();
    }
  }
  async function attach(file?:File) {
    if (!file || uploading || disabled) return;
    uploading=true;
    error='';
    try {
      const img=await picture(file);
      if (value.length+img.length>600000) throw Error();
      command('insertHTML',img);
    } catch {error='Choose a smaller PNG, JPEG or WebP image.';}
    finally {uploading=false;input.value='';}
  }
  function paste(data:DataTransfer|null) {
    if (data?.files.length) void attach(data.files[0]);
    else if (data) command('insertText',data.getData('text/plain'));
  }
  function insertFormula() {
    if (!formula.trim()) return;
    command('insertText','\\('+formula.trim()+'\\)');
    math=false;
    formula='';
  }
</script>

<div class="min-w-0">
  <div class="mb-2 flex min-h-7 items-center justify-between gap-2">
    <span class="text-sm font-medium text-base-content/70">{label}</span>
    {#if cloze}<button type="button" class="btn btn-ghost btn-xs text-primary" onmousedown={e=>e.preventDefault()} onclick={hide}>[...] Add hidden part</button>{/if}
  </div>
  <div class="overflow-hidden rounded-xl border border-base-300 bg-base-100 focus-within:border-primary">
    <div role="toolbar" tabindex="-1" aria-label="Format {side}" class="flex flex-wrap items-center gap-0.5 border-b border-base-300 p-1.5"
      onmousedown={e=>e.preventDefault()}>
      <button type="button" class="btn btn-ghost btn-xs font-bold" aria-label="Bold {side}" onclick={()=>command('bold')}>B</button>
      <button type="button" class="btn btn-ghost btn-xs italic" aria-label="Italic {side}" onclick={()=>command('italic')}>I</button>
      {#each ['#3975ce','#008575','#b34a75'] as color}
        <button type="button" class="grid size-6 place-items-center rounded hover:bg-base-200" aria-label="Color {side} {color}" onclick={()=>command('foreColor',color)}><span class="size-3 rounded-full" style:background={color}></span></button>
      {/each}
      <button type="button" class="btn btn-ghost btn-xs" title="Bullet list" aria-label="List {side}" onclick={()=>command('insertUnorderedList')}><List size={15}/></button>
      <button type="button" class="btn btn-ghost btn-xs" title="Insert table" aria-label="Table {side}" onclick={()=>command('insertHTML','<table><tbody><tr><th>Term</th><th>Definition</th></tr><tr><td>…</td><td>…</td></tr></tbody></table><br>')}><Table size={15}/></button>
      <button type="button" class="btn btn-ghost btn-xs" title="Insert formula" aria-label="Formula {side}" aria-expanded={math} onclick={()=>math=!math}><Sigma size={15}/></button>
      <button type="button" class="btn btn-ghost btn-xs" title="Upload or drop an image" aria-label="Image {side}" onclick={()=>input.click()}><Image size={15}/></button>
      <input hidden type="file" accept="image/png,image/jpeg,image/webp" bind:this={input} onchange={()=>attach(input.files?.[0])}/>
    </div>
    {#if math}
      <div class="flex gap-2 p-2">
        <input class="input input-sm min-w-0 flex-1" aria-label="LaTeX {side}" placeholder="LaTeX, e.g. x^2" bind:value={formula}
          onkeydown={e=>{if(e.key==='Enter'){e.preventDefault();insertFormula();}}}/>
        <button type="button" class="btn btn-primary btn-sm" onclick={insertFormula}>Insert</button>
      </div>
    {/if}
    <div bind:this={el} role="textbox" aria-label={label} aria-multiline="true" tabindex="0" dir="auto"
      class="rich-field max-h-80 min-h-28 overflow-auto p-3 whitespace-pre-wrap outline-none empty:before:text-base-content/50 empty:before:content-[attr(data-hint)]"
      contenteditable={!disabled} data-hint={placeholder} oninput={update} onblur={remember} onkeyup={remember} onmouseup={remember}
      onpaste={e=>{e.preventDefault();paste(e.clipboardData)}} ondragover={e=>e.preventDefault()} ondrop={e=>{e.preventDefault();paste(e.dataTransfer)}}>
    </div>
  </div>
  {#if error}<p role="alert" class="mt-1 text-sm text-error">{error}</p>{/if}
</div>
