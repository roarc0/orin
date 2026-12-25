<script lang="ts">
  import { page } from '$app/state';
  import { onMount } from 'svelte';
  import { autoVoice, language, scriptLanguage, spokenText } from '#lib/practice.ts';
  import Volume from '@lucide/svelte/icons/volume-2';
  import Stop from '@lucide/svelte/icons/square';
  let {text,label,listen=false,deckId,side,rate=$bindable(1)}:{
    text:string; label:string; listen?:boolean;deckId:string;side:string;rate?:number
  }=$props();
  const preference=$derived(['orin:voice',page.data.user?.id ?? 'offline',deckId,side].join(':'));
  const speech=$derived(spokenText(text));
  const script=$derived(scriptLanguage(speech.split('\n')[0]));
  const voiceKey=$derived(script ? preference+':'+script : preference);
  let voice=$state('');
  function selectVoice(event:Event){
    stop();
    voice=(event.currentTarget as HTMLSelectElement).value;
    try{localStorage.setItem(voiceKey,voice)} catch {}
  }
  let expanded=$state(false);
  let voices=$state.raw<SpeechSynthesisVoice[]>([]);
  let detected=$state('');
  let playing=$state(false);
  let error=$state('');
  let utterance:SpeechSynthesisUtterance|undefined;
  const synth=globalThis.speechSynthesis;
  const chosen=$derived(voice ? voices.find(v=>v.voiceURI===voice) : autoVoice(voices,detected,navigator.language));
  function stop(){
    if (utterance) {utterance=undefined;synth?.cancel();}
    playing=false;
  }
  $effect(()=>{
    const key=voiceKey;
    try{voice=localStorage.getItem(key)??''} catch {voice=''}
  });
  onMount(()=>{
    function refresh(){voices=synth?.getVoices().filter(v=>v.localService).sort((a,b)=>a.lang.localeCompare(b.lang)) ?? [];}
    refresh();
    synth?.addEventListener('voiceschanged',refresh);
    return ()=>{stop();synth?.removeEventListener('voiceschanged',refresh)};
  });
  $effect(()=>{
    const value=speech;
    let active=true;
    if(value && (expanded||listen)) {
      detected='';
      void language(value).then(lang=>{if(active) detected=lang});
    }
    return ()=>{active=false;stop()};
  });
  function play(){
    if(!chosen || !speech || !synth)return;
    if(playing){stop();return;}
    error='';
    synth.cancel();
    const u=new SpeechSynthesisUtterance(speech);
    utterance=u;
    u.voice=chosen;u.lang=chosen.lang;u.rate=rate;
    u.onend=()=>{if(utterance===u){utterance=undefined;playing=false;}};
    u.onerror=e=>{
      if(utterance!==u)return;
      utterance=undefined;
      playing=false;
      if(e.error!=='canceled' && e.error!=='interrupted') error='Could not play audio. Try another local voice.';
    };
    playing=true;
    synth.speak(u);
  }
</script>

{#if speech}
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
        {#if !chosen && detected}<p class="w-full">No matching local voice. Choose a voice above.</p>
        {:else if chosen && !voice}<span class="text-xs text-base-content/65">{chosen.name} · {chosen.lang}</span>{/if}
      {:else}<p>No local voice available. Install a device voice or use standard review.</p>{/if}
      {#if error}<p role="alert">{error}</p>{/if}
    </div>
  {/if}
{/if}
