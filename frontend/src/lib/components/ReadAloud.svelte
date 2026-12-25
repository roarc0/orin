<script lang="ts">
  import { page } from '$app/state';
  import { onMount } from 'svelte';
  import { language } from '#lib/practice.ts';
  import Volume from '@lucide/svelte/icons/volume-2';
  import Stop from '@lucide/svelte/icons/square';
  let {text,label,listen=false,deckId,side,rate=$bindable(1)}:{
    text:string; label:string; listen?:boolean;deckId:string;side:string;rate?:number
  }=$props();
  const preference=$derived(['orin:voice',page.data.user?.id ?? 'offline',deckId,side].join(':'));
  let voice=$state('');
  function selectVoice(event:Event){
    stop();
    voice=(event.currentTarget as HTMLSelectElement).value;
    try{localStorage.setItem(preference,voice)} catch {}
  }
  let expanded=$state(false);
  let voices=$state.raw<SpeechSynthesisVoice[]>([]);
  let detected=$state('');
  let playing=$state(false);
  let error=$state('');
  let utterance:SpeechSynthesisUtterance|undefined;
  const synth=globalThis.speechSynthesis;
  const chosen=$derived(voices.find(v=>voice?v.voiceURI===voice:v.lang.split(/[-_]/)[0]===detected));
  function stop(){
    if (utterance) {utterance=undefined;synth?.cancel();}
    playing=false;
  }
  onMount(()=>{
    try{voice=localStorage.getItem(preference)??''} catch {}
    function refresh(){voices=synth?.getVoices().filter(v=>v.localService).sort((a,b)=>a.lang.localeCompare(b.lang)) ?? [];}
    refresh();
    synth?.addEventListener('voiceschanged',refresh);
    return ()=>{stop();synth?.removeEventListener('voiceschanged',refresh)};
  });
  $effect(()=>{
    const value=text;
    let active=true;
    if(expanded||listen) {
      detected='';
      void language(value).then(lang=>{if(active) detected=lang});
    }
    return ()=>{active=false;stop()};
  });
  function play(){
    if(!chosen || !text || !synth)return;
    if(playing){stop();return;}
    error='';
    const u=new SpeechSynthesisUtterance(text);
    utterance=u;
    u.voice=chosen;u.lang=chosen.lang;u.rate=rate;
    u.onend=()=>{if(utterance===u){utterance=undefined;playing=false;}};
    u.onerror=()=>{if(utterance===u){playing=false;error='Could not play audio. Try another local voice.';}};
    playing=true;
    synth.speak(u);
  }
</script>

{#if text}
  {#if !listen}
    <button class="btn btn-ghost btn-sm btn-square text-base-content/65" title={label} aria-label={label} aria-expanded={expanded} onclick={()=>expanded=!expanded}><Volume size={17}/></button>
  {/if}
  {#if expanded || listen}
    <div class="mx-auto my-2 flex max-w-full flex-wrap items-center justify-center gap-2 text-sm">
      {#if voices.length}
        <button class="btn btn-primary {listen?'btn-lg':'btn-sm btn-soft'}" disabled={!chosen} onclick={play}>
          {#if playing}<Stop size={16}/> Stop{:else}<Volume size={17}/> {listen?'Play prompt':'Play'}{/if}
        </button>
        <select class="select select-sm w-36 max-w-full" aria-label="{label} voice" value={voice} onchange={selectVoice}>
          <option value="">Auto {detected?'· '+detected:''}</option>
          {#each voices as v}<option value={v.voiceURI}>{v.lang} · {v.name}</option>{/each}
        </select>
        <select class="select select-sm w-20" aria-label="{label} speed" bind:value={rate} onchange={stop}>
          {#each [0.65,0.8,1,1.2] as speed}<option value={speed}>{speed}×</option>{/each}
        </select>
        {#if !chosen && detected}<p class="w-full">Choose a local voice for this language.</p>{/if}
      {:else}<p>No local voice available. Install a device voice or use standard review.</p>{/if}
      {#if error}<p role="alert">{error}</p>{/if}
    </div>
  {/if}
{/if}
