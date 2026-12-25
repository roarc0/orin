<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import Left from '@lucide/svelte/icons/chevron-left';
  import Right from '@lucide/svelte/icons/chevron-right';
  import X from '@lucide/svelte/icons/x';

  let { children, title='Edit note', saving, dirty, index=0, count=1, onmove, oncancel }:{
    children:Snippet; title?:string; saving:boolean; dirty:boolean;
    index?:number; count?:number; onmove?:(index:number)=>void; oncancel:()=>void;
  }=$props();
  let dialog:HTMLDialogElement;
  onMount(()=>{
    dialog.showModal();
    return ()=>dialog.close();
  });
  $effect(()=>{
    index;
    dialog.querySelector<HTMLElement>('[contenteditable]')?.focus({preventScroll:true});
    dialog.querySelector('.modal-box')?.scrollTo(0,0);
  });
</script>

<dialog bind:this={dialog} class="modal justify-items-end" aria-label="Note details"
  oncancel={e=>{e.preventDefault();if(!saving) oncancel()}}>
  <div class="modal-box flex h-dvh max-h-dvh w-full max-w-2xl flex-col gap-5 rounded-none p-5 sm:p-7 [&>*]:shrink-0">
    <header class="flex items-center gap-1">
      <h2 class="mr-auto text-lg font-semibold">{title}</h2>
      {#if onmove && count>1}
        <span class="mr-1 text-xs tabular-nums text-base-content/65">{index+1} / {count}</span>
        <button class="btn btn-sm btn-ghost btn-square" disabled={dirty||saving||index<=0} onclick={()=>onmove?.(index-1)} aria-label="Previous note"><Left size={17}/></button>
        <button class="btn btn-sm btn-ghost btn-square" disabled={dirty||saving||index>=count-1} onclick={()=>onmove?.(index+1)} aria-label="Next note"><Right size={17}/></button>
      {/if}
      <button class="btn btn-ghost btn-square btn-sm" disabled={saving} aria-label="Close" onclick={oncancel}><X size={18}/></button>
    </header>
    {@render children()}
  </div>
</dialog>
