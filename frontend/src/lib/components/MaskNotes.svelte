<script lang="ts">
  import { pictureURL } from '#lib/editor.ts';
  import { noteClient } from '#lib/api/client.ts';
  import Scan from '@lucide/svelte/icons/scan';
  let { deckId,onsaved }:{deckId:string;onsaved:()=>Promise<void>}=$props();
  type Mask={left:number;top:number;right:number;bottom:number;label:string};
  let dialog:HTMLDialogElement;
  let image=$state<HTMLImageElement>()!;
  let url=$state('');
  let width=$state(0),height=$state(0);
  let masks=$state<Mask[]>([]);
  let draft=$state<Mask>();
  let origin:{x:number;y:number;id:number}|undefined;
  let prompt=$state('');
  let busy=$state(false);
  let error=$state('');
  let message=$state('');
  async function load(file?:File){
    if(!file || busy)return;
    busy=true;
    error='';
    try{
      const data=await pictureURL(file);
      width=height=0;
      url=data;
      masks=[];
    }catch{error='Choose a smaller PNG, JPEG or WebP image up to 10 MB.'}
    finally{busy=false}
  }
  function point(e:PointerEvent){
    const r=image.getBoundingClientRect();
    return {x:Math.round(width*Math.max(0,Math.min(1,(e.clientX-r.left)/r.width))),y:Math.round(height*Math.max(0,Math.min(1,(e.clientY-r.top)/r.height)))};
  }
  function start(e:PointerEvent){
    if(!width || !e.isPrimary || e.button!==0 || masks.length>=12 || busy)return;
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    origin={...point(e),id:e.pointerId};
  }
  function move(e:PointerEvent){
    if(!origin || origin.id!==e.pointerId)return;
    const {x,y}=point(e);
    draft={left:Math.min(x,origin.x),top:Math.min(y,origin.y),right:Math.max(x,origin.x),bottom:Math.max(y,origin.y),label:''};
  }
  function finish(e:PointerEvent){
    if(origin?.id!==e.pointerId)return;
    move(e);
    if(draft && draft.right-draft.left>=3 && draft.bottom-draft.top>=3)masks.push(draft);
    origin=draft=undefined;
  }
  function saveBox(){
    masks.push({left:0,top:0,right:Math.ceil(width/4),bottom:Math.ceil(height/8),label:''});
  }
  async function save(){
    if(!masks.length || busy)return;
    busy=true;error='';
    try {
      const jpeg=Uint8Array.from(atob(url.split(',')[1]),c=>c.charCodeAt(0));
      const {saved}=await noteClient.maskNotes({deckId,jpeg,masks,prompt});
      const skipped=masks.length-saved;
      message=saved+' '+(saved===1?'card':'cards')+' added'+(skipped?' · '+skipped+' already in deck':'');
      masks=[];url=prompt='';
      dialog.close();
      await onsaved();
    }catch{error='Could not save. Check the boxes are distinct and inside the image. Retry to skip already saved cards.'}
    finally{busy=false}
  }
</script>

<button class="btn btn-sm btn-soft" onclick={()=>{message='';dialog.showModal()}}><Scan size={16}/>Mask image</button>
{#if message}<span class="text-sm text-primary" role="status">{message}</span>{/if}
<dialog class="modal" bind:this={dialog} aria-label="Mask image" oncancel={e=>busy && e.preventDefault()}>
  <form class="modal-box max-w-4xl space-y-4" onsubmit={e=>{e.preventDefault();void save()}}>
    <h2 class="text-xl font-semibold">Mask image</h2>
    <p class="text-sm text-base-content/75">Draw up to 12 boxes over labels. Each card hides one area. Reveal the answer to see the original image.</p>
    <fieldset class="space-y-3" disabled={busy}>
      <input type="file" class="file-input w-full" aria-label="Choose diagram" accept="image/png,image/jpeg,image/webp" onchange={e=>{void load(e.currentTarget.files?.[0]);e.currentTarget.value=''}}/>
      {#if url}
        <input class="input w-full" aria-label="Diagram prompt" placeholder="Identify the hidden area." maxlength="120" bind:value={prompt}/>
        <div class="relative mx-auto w-fit max-w-full touch-none cursor-crosshair select-none overflow-hidden rounded-lg" role="group" aria-label="Draw masks"
          onpointerdown={start} onpointermove={move} onpointerup={finish} onpointercancel={()=>{origin=draft=undefined}}>
          <img bind:this={image} src={url} alt="Diagram to mask" draggable="false" class="block max-h-[50dvh] max-w-full" onload={()=>{width=image.naturalWidth;height=image.naturalHeight}}/>
          {#each draft?[...masks,draft]:masks as m,i}
            <span class="pointer-events-none absolute grid place-items-center overflow-hidden border border-white bg-[#2e4eae] text-xs font-bold text-white"
              style:left={m.left/width*100+'%'} style:top={m.top/height*100+'%'} style:width={(m.right-m.left)/width*100+'%'} style:height={(m.bottom-m.top)/height*100+'%'}>{i+1}</span>
          {/each}
        </div>
        <button type="button" class="btn btn-sm btn-ghost" disabled={!width || masks.length>=12} onclick={saveBox}>+ Add box by coordinates</button>
        {#each masks as m,i}
          <div class="flex flex-wrap items-center gap-2">
            <strong>{i+1}</strong>
            <input class="input input-sm min-w-32 flex-1" aria-label="Answer {i+1}" placeholder="Answer label (optional)" bind:value={m.label} maxlength="120"/>
            <button type="button" class="btn btn-ghost btn-sm" aria-label="Remove box {i+1}" onclick={()=>masks.splice(i,1)}>Remove</button>
            <details class="w-full text-xs">
              <summary class="cursor-pointer">Adjust box</summary>
              <div class="mt-1 flex flex-wrap gap-2">
                {#each (['left','top','right','bottom'] as const) as edge}
                  <label>{edge}<input type="number" class="input input-xs ml-1 w-20" min="0" max={edge==='left'||edge==='right'?width:height} required bind:value={m[edge]}/></label>
                {/each}
              </div>
            </details>
          </div>
        {/each}
      {/if}
    </fieldset>
    {#if error}<p role="alert" class="text-error">{error}</p>{/if}
    <div class="flex justify-end gap-2">
      <button class="btn btn-ghost" type="button" disabled={busy} onclick={()=>dialog.close()}>Close</button>
      <button class="btn btn-primary" disabled={busy || !masks.length || masks.some(m=>m.right<=m.left || m.bottom<=m.top)}>Add {masks.length} {masks.length===1?'card':'cards'}</button>
    </div>
  </form>
</dialog>
