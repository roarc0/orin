<script lang="ts">
  import {visibleFields,type Layout} from '#lib/templates.ts';
  import {plain} from '#lib/format.ts';
  import CardText from './CardText.svelte';
  import ReadAloud from './ReadAloud.svelte';
  let {layout,values,direction='front',answer=false,preview=false,sample=false,deckId='',rate=$bindable(1)}:{
    layout:Layout;values:Record<string,string>;direction?:string;answer?:boolean;preview?:boolean;sample?:boolean;deckId?:string;rate?:number
  }=$props();
</script>

{#if direction==='listen' && !answer && !preview}
  <ReadAloud listen text={plain(values.back||'')} label="Listen" {deckId} side="back" lang={layout.fields.find(f=>f.key==='back')?.lang} bind:rate/>
{:else}
  {#each visibleFields(layout,direction,answer) as f (f.key)}
    {#if values[f.key] || sample}
      <div class="my-2 min-w-0 [overflow-wrap:anywhere]" style:text-align={f.align||'center'}>
        {#if f.key.startsWith('x') && values[f.key]}<p class="mb-1 text-xs font-medium opacity-60">{f.label}</p>{/if}
        <span class="whitespace-pre-wrap leading-snug [unicode-bidi:plaintext]" dir="auto" lang={f.lang || undefined}
          style:font-size={(f.size||20)+'px'} style:font-weight={f.bold?700:400} style:color={f.color||undefined}>
          <CardText text={values[f.key]||f.label}/>
        </span>
        {#if !preview}
          <ReadAloud text={plain(values[f.key])} label={'Read '+f.label+' aloud'} {deckId} side={f.key} lang={f.lang} bind:rate/>
        {/if}
      </div>
    {/if}
  {/each}
{/if}
