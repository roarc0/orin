<script lang="ts">
  import {layoutOf} from '#lib/templates.ts';
  import TemplateFace from './TemplateFace.svelte';
  import ClozePrompt from './ClozePrompt.svelte';
  import CardText from './CardText.svelte';
  import ReadAloud from './ReadAloud.svelte';
  import { fade } from 'svelte/transition';
  import { plain } from '#lib/format.ts';
  import { compare,sides } from '#lib/practice.ts';
  let {front,back,active,mode,fields={},template,typed=$bindable(''),revealed=$bindable(),deckId,rate=$bindable()}:{
    front:string; back:string;fields?:Record<string,string>;template?:string;active?:number;mode:string;typed?:string;revealed:boolean;deckId:string;rate:number;
  }=$props();
  const layout=$derived(layoutOf(fields.orin_layout));
  const direction=$derived(mode==='reverse'||mode==='listen'?mode:mode==='standard'?template:'front');
  const content=$derived(sides(front,back,active));
  const reversed=$derived(!active && !!content.answer && (mode==='reverse'||mode==='listen'));
  const listening=$derived(mode==='listen' && reversed);
  const motion=()=>matchMedia('(prefers-reduced-motion: reduce)').matches?0:160;
  const diff=$derived(revealed && typed ? compare(typed,content.answer) : null);
</script>

{#if active && (mode==='listen'||mode==='reverse')}
  <p class="mb-3 text-xs text-base-content/65">Fill in the blank · standard review</p>
{/if}
{#if layout}
  {#if direction!=='listen' || !revealed}
    <TemplateFace {layout} values={fields} {direction} {deckId} bind:rate/>
  {/if}
{:else if listening && !revealed}
  <ReadAloud listen text={content.answer} label="Listen" {deckId} side="back" bind:rate/>
  <p class="mt-4 text-sm text-base-content/70">Listen and recall the other side.</p>
{:else}
  <div in:fade={{duration:motion()}} role="status" class={['mx-auto max-w-[38rem] whitespace-pre-wrap leading-relaxed font-semibold tracking-tight motion-safe:transition-[font-size,color]',
    revealed && !active?'text-lg text-base-content/75 sm:text-xl':front.length>160?'text-xl sm:text-2xl':'text-balance text-2xl sm:text-[2rem]']} dir="auto">
    {#if active}<ClozePrompt text={front} {active} {revealed}/>{:else}<CardText text={reversed?content.first:front}/>{/if}
  </div>
  {#if reversed}
    <ReadAloud text={content.answer} label="Read prompt aloud" {deckId} side="back" bind:rate/>
  {:else}
    <ReadAloud text={content.cue} label="Read question aloud" {deckId} side="front" bind:rate/>
  {/if}
{/if}
{#if mode==='write' && !revealed}
  <form class="mx-auto mt-4 max-w-sm" onsubmit={e=>{e.preventDefault();revealed=true}}>
    <input class="input w-full text-center" dir="auto" aria-label="Your answer" placeholder="Type your answer" autocomplete="off" autocapitalize="off" spellcheck="false" bind:value={typed}/>
    <p class="mt-2 text-xs text-base-content/60">{active?'Type the hidden words':'Compare with the first answer line'} · Enter to check</p>
  </form>
{/if}
{#if revealed}
  {#if typed}
    <div class="mt-3 text-sm">
      {#if diff?.every(run=>run.kind==='same')}<strong>Matches the answer</strong>
      {:else if diff}
        <p dir="auto" class="text-xl">{#each diff as run}{#if run.kind==='extra'}<del class="bg-error/20">{run.text}</del>{:else if run.kind==='missing'}<ins class="bg-success/25">{run.text}</ins>{:else}{run.text}{/if}{/each}</p>
        <p class="mt-1 text-xs text-base-content/65">Crossed out · extra &nbsp; Underlined · missing</p>
      {:else}<p dir="auto">{typed}</p>{/if}
    </div>
  {/if}
  {#if layout}
    <div in:fade={{duration:motion()}} role="status" class="mt-4 border-t border-base-300 pt-3">
      {#if direction==='listen'}<TemplateFace {layout} values={fields} direction="reverse" {deckId} bind:rate/>{/if}
      <TemplateFace {layout} values={fields} {direction} {deckId} answer bind:rate/>
    </div>
  {:else if back || active}
    <div class="mx-auto mb-4 mt-2 h-px w-12 bg-primary/40"></div>
    <p role="status" in:fade={{duration:motion()}} dir="auto" class="mx-auto max-w-[38rem] whitespace-pre-wrap text-xl font-medium leading-relaxed sm:text-2xl"><CardText text={reversed?front:content.first}/></p>
    {#if reversed}<ReadAloud text={content.cue} label="Read answer aloud" {deckId} side="front" bind:rate/>
    {:else}<ReadAloud text={active?content.answer:content.spoken} example={!active && content.spoken===content.answer?plain(content.rest):''} label="Read answer aloud" {deckId} side="back" bind:rate/>{/if}
    {#if content.reading}
      <details class="mx-auto my-2 w-fit"><summary class="cursor-pointer text-sm text-primary">Pronunciation</summary><p dir="auto"><CardText text={content.reading}/></p></details>
    {/if}
    {#if content.rest}<p dir="auto" class="mt-3 whitespace-pre-wrap text-base leading-relaxed text-base-content/75"><CardText text={content.rest}/></p>{/if}
  {/if}
{/if}
