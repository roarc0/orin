<script lang="ts">
  import { onMount } from 'svelte';
  import { Progress } from '#lib/progress.svelte.ts';
  import { agentClient } from '#lib/api/client.ts';
  import type { Document as Saved, Model } from '$api/agent/v1/agent_pb.js';
  import { readFile } from './read.ts';

  let { doc, model, attach, disabled }:{
    doc:Saved; model:Model|null; attach:(name:string, text:string)=>void; disabled:boolean
  }=$props();
  const sync=new Progress('highlights');
  type Marks=Record<string,[number,number]>;
  let marks=$state<Marks>({});
  let loaded=$state(false);
  let page=$state(0);
  let body=$state<HTMLParagraphElement>()!;
  let picker=$state<HTMLInputElement>()!;
  let question=$state('');
  let answer=$state('');
  let asking=$state(false);
  let error=$state('');
  let selectionError=$state('');
  const pages=$derived(doc.text.split('\f'));
  const current=$derived(pages[page]);
  const key=$derived(doc.id+'/'+page);
  const mark=$derived(marks[key]);
  const passage=$derived((mark?current.slice(...mark):current).trim());
  const summaries=$derived(doc.summaries.filter(s=>{
    const range=s.name.match(/ · p\. (\d+)(?:–(\d+))?/);
    return !range || (+range[1]<=page+1 && +(range[2]||range[1])>=page+1);
  }));
  onMount(()=>{
    void sync.load().then(payload=>{
      const data=JSON.parse(payload||'{}');
      for(const [id,pair] of Object.entries(data??{})){
        if(Array.isArray(pair) && pair.length===2 && pair.every(Number.isSafeInteger) && pair[0]>=0 && pair[1]>pair[0]) marks[id]=[pair[0],pair[1]];
      }
      loaded=true;
    });
  });
  function highlight(clear=false,sentence=false){
    selectionError='';
    if(clear) delete marks[key];
    else{
      const selection=window.getSelection();
      if(!selection?.rangeCount || (!sentence && !selection.toString().trim()) || !body.contains(selection.getRangeAt(0).commonAncestorContainer)){
        selectionError='Select words in the extracted text first.';return;
      }
      const range=selection.getRangeAt(0);
      const before=range.cloneRange();
      before.selectNodeContents(body);
      before.setEnd(range.startContainer,range.startOffset);
      const start=before.toString().length;
      if(sentence){
        const span=Array.from(new Intl.Segmenter(undefined,{granularity:'sentence'}).segment(current)).find(s=>s.index+s.segment.length>start);
        if(!span)return;
        marks[key]=[span.index,span.index+span.segment.length];
      }else marks[key]=[start,start+range.toString().length];
      selection.removeAllRanges();
    }
    answer=error='';
    sync.save(JSON.stringify(marks),0);
  }
  async function ask(){
    if(!model || asking || !question.trim()) return;
    asking=true;
    error=answer='';
    try{
      answer=(await agentClient.askDocument({id:doc.id,passage,question:question.trim(),endpoint:model.endpoint,model:model.name},{timeoutMs:95000})).answer;
    } catch {error='Could not answer from this passage. Check the model and retry.'}
    finally {asking=false}
  }

  let pdf=$state.raw<import('pdfjs-dist').PDFDocumentProxy>();
  let canvas=$state<HTMLCanvasElement>();
  let pdfError=$state('');
  let opening=$state(false);
  async function original(file?:File){
    if(!file) return;
    opening=true;
    pdfError='';
    try{
      const check=await readFile(file,()=>{});
      if(check.text!==doc.text) throw Error();
      const lib=await import('pdfjs-dist');
      pdf=await lib.getDocument({data:await file.arrayBuffer()}).promise;
    } catch {pdfError='Choose the original PDF with matching text.'}
    finally {opening=false}
  }
  $effect(()=>{
    const source=pdf;
    return ()=>{void source?.loadingTask.destroy()};
  });
  $effect(()=>{
    const source=pdf, target=canvas, number=page+1;
    if(!source || !target) return;
    let cancelled=false;
    let task:import('pdfjs-dist').RenderTask|undefined;
    void source.getPage(number).then(async sheet=>{
      if(cancelled)return;
      const base=sheet.getViewport({scale:1});
      const viewport=sheet.getViewport({scale:1800/Math.max(base.width,base.height)});
      target.width=viewport.width;
      target.height=viewport.height;
      task=sheet.render({canvas:target,viewport});
      await task.promise;
    }).catch(()=>{if(!cancelled)pdfError='Could not display this page.'});
    return ()=>{cancelled=true;task?.cancel()};
  });
</script>

<div class="grid min-w-0 gap-4 text-sm lg:grid-cols-[1.4fr_1fr]">
  <div class="min-w-0 space-y-3">
    <div class="flex flex-wrap items-center gap-2">
      {#if pages.length>1}
        <select class="select select-sm w-auto" aria-label="Page" disabled={asking} bind:value={page} onchange={()=>answer=error=selectionError=''}>
          {#each pages as _,i}<option value={i}>Page {i+1} of {pages.length}</option>{/each}
        </select>
      {/if}
      {#if /\.pdf$/i.test(doc.name)}
        {#if pdf}<button class="btn btn-ghost btn-sm" onclick={()=>pdf=undefined}>Close PDF</button>
        {:else}
          <button class="btn btn-soft btn-sm" disabled={opening} onclick={()=>picker.click()}>{opening?'Opening…':'Show original PDF'}</button>
          <input hidden type="file" accept=".pdf" aria-label="Original PDF" bind:this={picker} onchange={()=>{void original(picker.files?.[0]);picker.value=''}}/>
        {/if}
      {/if}
    </div>
    {#if pdfError}<p role="alert">{pdfError}</p>{/if}
    <div class="max-h-[45dvh] overflow-auto rounded-xl border border-base-300 p-4 lg:max-h-[55dvh]">
      {#if pdf}{#key page}<canvas class="mb-4 w-full" bind:this={canvas} aria-label="PDF page {page+1}"></canvas>{/key}{/if}
      {#key page}
        <p dir="auto" class="select-text whitespace-pre-wrap leading-7 [overflow-wrap:anywhere]" data-passage bind:this={body}>{#if mark}{current.slice(0,mark[0])}<mark class="bg-warning/40 text-inherit">{current.slice(...mark)}</mark>{current.slice(mark[1])}{:else}{current}{/if}</p>
      {/key}
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <button class="btn btn-sm btn-soft" disabled={asking||!loaded} onmousedown={e=>e.preventDefault()} onclick={()=>highlight()}>Highlight selection</button>
      {#if typeof Intl.Segmenter==='function'}<button class="btn btn-sm btn-soft" disabled={asking||!loaded} onmousedown={e=>e.preventDefault()} onclick={()=>highlight(false,true)}>Highlight sentence</button>{/if}
      {#if mark}<button class="btn btn-sm btn-ghost" disabled={asking} onclick={()=>highlight(true)}>Clear highlight</button>{/if}
      <span class="text-xs text-base-content/65" role="status">{sync.warning||sync.status}</span>
    </div>
    {#if selectionError}<p role="alert">{selectionError}</p>{/if}
  </div>
  <div class="min-w-0 space-y-3">
    {#if summaries.length}
      <details open>
        <summary class="cursor-pointer font-semibold">Section summaries</summary>
        <div class="mt-2 max-h-44 overflow-auto rounded-xl bg-base-200 p-3">
          {#each summaries as part}<p class="mb-2 whitespace-pre-wrap leading-relaxed [overflow-wrap:anywhere]">{part.summary}</p>{/each}
        </div>
      </details>
    {/if}
    <h3 class="font-semibold">{mark?'Your highlight':'This page'} · {passage.length.toLocaleString()} characters</h3>
    <button class="btn btn-primary btn-sm" disabled={disabled || !passage || asking} onclick={()=>attach(doc.name.slice(0,92)+' · p. '+(page+1)+(mark?' highlight':''),passage)}>Draft cards from {mark?'highlight':'page'}</button>
    <form class="space-y-2 border-t border-base-300 pt-3" onsubmit={e=>{e.preventDefault();void ask()}}>
      <label class="font-medium">Ask about {mark?'this highlight':'this page'}
        <textarea bind:value={question} class="textarea mt-1 w-full" placeholder="What is the key idea?" maxlength="600" disabled={asking}></textarea>
      </label>
      <p class="text-xs text-base-content/70">{passage.length>8000?'Highlight up to 8,000 characters to ask a question.':'Only the question and '+(mark?'highlight':'page')+' go to '+(model?.name||'the selected model')+'.'}</p>
      <button class="btn btn-sm btn-soft btn-primary" disabled={asking || !passage || passage.length>8000 || !question.trim() || model?.status!=='ready'}>{asking?'Thinking…':'Ask'}</button>
    </form>
    {#if error}<p role="alert">{error}</p>{/if}
    {#if answer}<p role="status" class="whitespace-pre-wrap leading-relaxed [overflow-wrap:anywhere]">{answer}</p>{/if}
  </div>
</div>
