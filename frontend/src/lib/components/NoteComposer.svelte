<script lang="ts">
  import { Code, ConnectError } from '@connectrpc/connect';
  import CardText from '#lib/components/CardText.svelte';
  import { tick, untrack } from 'svelte';
  import { plain } from '#lib/format.ts';
  import { clozeIds } from '#lib/cloze.ts';
  import ClozePrompt from './ClozePrompt.svelte';
  import RichField from './RichField.svelte';
  import FieldSuggestion from './FieldSuggestion.svelte';
  import {notify} from '#lib/notice.svelte.ts';
  import TemplatePicker from './TemplatePicker.svelte';
  import {layoutOf,directions} from '#lib/templates.ts';
  import Plus from '@lucide/svelte/icons/plus';

  let {
    onsubmit, options=[],
    adding = false,
    edit,
    dirty=$bindable(false),
    active,
    oncancel,
  }: {
    onsubmit: (type: 'basic' | 'cloze', front: string, back: string, extra: Record<string,string>) => Promise<void>;
    options?:string[];
    adding?: boolean;
    dirty?:boolean;
    active?:number;
    edit?: { front: string; back: string; cloze: boolean; fields?:Record<string,string> };
    oncancel?: () => void;
  } = $props();

  let front = $state(untrack(() => edit?.front ?? ''));
  let back = $state(untrack(() => edit?.back ?? ''));
  let raw=$state(untrack(()=>edit?.fields?.orin_layout||''));
  const layout=$derived(layoutOf(raw));
  const initial=untrack(()=>Object.fromEntries(Object.entries(edit?.fields||{}).filter(([k])=>/^x[0-9]+$/.test(k))));
  let extra=$state({...initial});
  let uploads=$state<Record<string,boolean>>({});
  const loadingExtra=$derived(Object.values(uploads).some(Boolean));
  let frontEl:RichField;
  let frontUploading=$state(false);
  let backUploading=$state(false);

  let error = $state('');
  let saved = $state('');
  const isCloze = $derived(edit?.cloze ?? (!layout && front.includes('{{c')));
  const ids = $derived(isCloze ? clozeIds(front) : []);
  $effect(()=>{dirty=!!edit && (front!==(edit.front??'') || back!==(edit.back??'') || raw!==(edit.fields?.orin_layout||"") || JSON.stringify(initial)!==JSON.stringify(extra) || loadingExtra || frontUploading || backUploading)});
  const removedActive=$derived(active!==undefined && !ids.includes(active));
  const canSubmit = $derived(!loadingExtra && !removedActive && !frontUploading && !backUploading && plain(front) && (isCloze ? ids.length : plain(back)));

  async function submit() {
    if (!canSubmit || adding) return;
    error = saved = '';
    try {
      await onsubmit(isCloze ? 'cloze' : 'basic', front.trim(), back.trim(), layout ? {orin_layout:raw,...Object.fromEntries(layout.fields.filter(f=>f.key.startsWith('x')).map(f=>[f.key,extra[f.key]||'']))} : {});
      if (edit) {notify('Note saved');return}
      const count=layout?directions(layout).length:ids.length;
      extra={};
      saved = count > 1 ? count + ' cards added' : 'Card added';
      front = back = '';
      await tick();
      frontEl?.focus();
    } catch (e) {
      error = e instanceof ConnectError && e.code===Code.Aborted ? 'This note changed elsewhere. Copy your edits and reopen it before saving.' : 'Could not confirm the save. Your draft is still here.';
    }
  }
</script>

<form class={!edit ? 'surface p-4 md:p-5' : ''} oninput={() => saved = error = ''} onsubmit={(event) => { event.preventDefault(); void submit(); }}>
  {#if !isCloze && (!edit || edit.fields)}
    <div class="mb-4"><TemplatePicker bind:raw {options} values={{front,back,...extra}} disabled={adding || loadingExtra} editing={!!layout && (!!edit || Object.values(extra).some(Boolean))}/></div>
  {/if}
  <fieldset disabled={adding} class="grid gap-4 sm:grid-cols-2">
    <RichField bind:this={frontEl} bind:value={front} bind:uploading={frontUploading} disabled={adding} side="front"
      label={layout?.fields.find(f=>f.key==='front')?.label || (isCloze?'Text':'Front')} cloze={!layout && (!edit || isCloze)} placeholder="Question, prompt, or term"/>
    <RichField bind:value={back} bind:uploading={backUploading} disabled={adding} side="back"
      label={layout?.fields.find(f=>f.key==='back')?.label || (isCloze?'Extra (optional)':'Back')} placeholder={isCloze?'Add context to show after reveal':'Answer, explanation, or detail'}/>
    {#each layout?.fields.filter(f=>f.key.startsWith('x'))??[] as field (field.key)}
      <RichField side={field.key} label={field.label} placeholder={field.cue?'Visible with the question':'Visible after reveal'}
        bind:value={()=>extra[field.key]||'',v=>extra[field.key]=v} bind:uploading={()=>uploads[field.key]??false,v=>uploads[field.key]=v} disabled={adding}/>
    {/each}
  </fieldset>
  {#if layout && !adding}
    <FieldSuggestion {layout} values={{front,back,...extra}} apply={(k,v)=>{if(k==='front')front=v;else if(k==='back')back=v;else extra[k]=v}}/>
  {/if}
  {#if front.trim() || back.trim()}
    <div class="mt-4 grid gap-3 rounded-xl bg-base-200 p-4 text-sm sm:grid-cols-2">
      <div class="min-w-0">
        <p class="mb-1 text-xs font-semibold opacity-65">Question preview</p>
        <div class="whitespace-pre-wrap [overflow-wrap:anywhere]" dir="auto">{#if isCloze}<ClozePrompt text={front} active={active??ids[0]}/>{:else}<CardText text={front}/>{/if}</div>
      </div>
      <div class="min-w-0">
        <p class="mb-1 text-xs font-semibold opacity-65">Answer preview</p>
        {#if isCloze}<div dir="auto"><ClozePrompt text={front} revealed/></div>{/if}
        <div class="whitespace-pre-wrap [overflow-wrap:anywhere]" dir="auto"><CardText text={back}/></div>
      </div>
    </div>
  {/if}
  {#if ids.length>1}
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
      {:else if removedActive}
        Keep blank c{active} while reviewing this card. Remove it from the deck editor instead.
      {:else if saved}
        <span class="font-semibold text-primary">{saved}</span>
      {:else if layout}<span class="opacity-70">{layout.name} · {directions(layout).join(' · ')}</span>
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
