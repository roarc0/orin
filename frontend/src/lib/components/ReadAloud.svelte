<script lang="ts">
  import { page } from '$app/state';
  import { onMount } from 'svelte';
  import { autoVoice, scriptLanguage, spokenText } from '#lib/practice.ts';
  import { speechPlan, localSpeechURL } from '#lib/speech.ts';
  import Pronunciation from './Pronunciation.svelte';
  import Volume from '@lucide/svelte/icons/volume-2';
  import Sliders from '@lucide/svelte/icons/sliders-horizontal';
  import Stop from '@lucide/svelte/icons/square';

  let {text,label,listen=false,deckId,side,rate=$bindable(1),example='',lang=''}:{
    text:string; label:string; listen?:boolean;deckId:string;side:string;rate?:number;example?:string;lang?:string
  }=$props();
  const preference=$derived(['orin:voice',page.data.user?.id ?? 'offline',deckId,side].join(':'));
  let full=$state(false);
  const speech=$derived(spokenText(text+(full?'\n'+example:'')));
  const synth=globalThis.speechSynthesis;
  const endpoint=localSpeechURL(import.meta.env.VITE_LOCAL_TTS_URL);
  const neural:Record<string,string>=Object.fromEntries((import.meta.env.VITE_LOCAL_TTS_VOICES||'').split(',').map((s:string)=>s.trim().split('=')));
  let expanded=$state(false);
  let voices=$state.raw<SpeechSynthesisVoice[]>([]);
  let plan=$state.raw<{lang:string;text:string}[]>([]);
  let choices=$state<Record<string,string>>({});
  const languages=$derived([...new Set(plan.map(p=>p.lang))]);
  let playing=$state(false);
  let error=$state('');
  let session:AbortController|undefined;
  let audio:HTMLAudioElement|undefined;
  let url='';
  let utterance:SpeechSynthesisUtterance|undefined;
  const local=(lang:string)=>endpoint && neural[lang] && choices[lang]==='local-ai';
  const chosen=(code:string)=>choices[code] ? voices.find(v=>v.voiceURI===choices[code]) : autoVoice(voices,code,lang || navigator.language);
  const ready=$derived(plan.length>0 && languages.every(lang=>local(lang)||chosen(lang)));

  function stop(){
    session?.abort();
    session=undefined;
    if(utterance){utterance=undefined;synth?.cancel()}
    audio?.pause();
    audio=undefined;
    if(url)URL.revokeObjectURL(url);
    url='';
    playing=false;
  }
  function selectVoice(lang:string,value:string){
    stop();
    choices[lang]=value;
    try{localStorage.setItem(preference+':lang:'+lang,value)}catch{}
  }
  onMount(()=>{
    function refresh(){voices=synth?.getVoices().filter(v=>v.localService).sort((a,b)=>a.lang.localeCompare(b.lang))??[]}
    refresh();
    synth?.addEventListener('voiceschanged',refresh);
    window.addEventListener('orin-playback',stop);
    return ()=>{stop();synth?.removeEventListener('voiceschanged',refresh);window.removeEventListener('orin-playback',stop)};
  });
  $effect(()=>{
    const value=speech,key=preference,preferred=lang.split('-')[0].toLowerCase();
    const controller=new AbortController();
    plan=[];
    error='';
    if(value) {
      void (preferred?Promise.resolve([{lang:preferred,text:value}]):speechPlan(value,controller.signal)).then(result=>{
        if(controller.signal.aborted)return;
        const saved:Record<string,string>={};
        for(const part of result){
          const script=scriptLanguage(part.text);
          try{
            saved[part.lang]=localStorage.getItem(key+':lang:'+part.lang)
              ?? (script===part.lang || !script && part.lang===navigator.language.split('-')[0] ? localStorage.getItem(key+(script?':'+script:'')) : '') ?? '';
          }catch{}
        }
        choices=saved;
        plan=result;
      });
    }
    return ()=>{controller.abort();stop()};
  });

  async function next(i:number,signal:AbortSignal){
    if(signal.aborted)return;
    const part=plan[i];
    if(!part){stop();return}
    const advance=()=>{if(!signal.aborted)void next(i+1,signal)};
    const fail=()=>{
      if(signal.aborted)return;
      stop();
      error='Could not play audio. Try another local voice.';
      expanded=true;
    };
    try{
      if(endpoint && local(part.lang)){
        const res=await fetch(endpoint,{method:'POST',signal,credentials:'omit',redirect:'error',referrerPolicy:'no-referrer',
          headers:{'Content-Type':'application/json'},
          body:JSON.stringify({input:part.text,model:import.meta.env.VITE_LOCAL_TTS_MODEL||'tts-1',voice:neural[part.lang],response_format:'wav'})});
        if(!res.ok)throw Error();
        const blob=await res.blob();
        if(signal.aborted)return;
        url=URL.createObjectURL(blob);
        audio=new Audio(url);
        audio.playbackRate=rate;
        audio.onended=()=>{if(!signal.aborted){URL.revokeObjectURL(url);url='';advance()}};
        audio.onerror=fail;
        await audio.play();
      }else{
        const voice=chosen(part.lang);
        if(!voice || !synth)throw Error();
        const u=new SpeechSynthesisUtterance(part.text);
        utterance=u;
        u.voice=voice;u.lang=voice.lang;u.rate=rate;
        u.onend=()=>{if(!signal.aborted){utterance=undefined;advance()}};
        u.onerror=fail;
        synth.speak(u);
      }
    }catch{fail()}
  }
  function play(){
    if(playing){stop();return}
    // Without a matching voice, show the voice settings instead.
    if(!ready){expanded=true;return}
    window.dispatchEvent(new Event('orin-playback'));
    error='';
    playing=true;
    session=new AbortController();
    void next(0,session.signal);
  }
  function clicked(event:MouseEvent & {currentTarget:HTMLButtonElement}){
    // After a pointer click, give Space back to the review shortcuts.
    if(event.detail)event.currentTarget.blur();
    play();
  }
</script>

{#if speech}
  {#if !listen}
    <span class="inline-flex items-center">
      <button class={['btn btn-ghost btn-square',playing?'text-primary':'text-base-content/75']} title={playing?'Stop':label} aria-label={playing?'Stop audio':label} disabled={!plan.length && !playing} onclick={clicked}>
        {#if playing}<Stop size={17}/>{:else}<Volume size={20}/>{/if}
      </button>
      <button class="btn btn-ghost btn-sm btn-square text-base-content/50" title="Voice and speed" aria-label="{label} settings" aria-expanded={expanded} onclick={()=>expanded=!expanded}><Sliders size={14}/></button>
    </span>
  {/if}
  {#if expanded || listen}
    <div class="mx-auto my-2 flex max-w-lg flex-wrap items-center justify-center gap-2 rounded-xl bg-base-200/70 p-3 text-sm">
      {#if listen}
        <button class="btn btn-primary btn-lg" disabled={!ready && !playing} onclick={clicked}>
          {#if playing}<Stop size={16}/> Stop{:else}<Volume size={17}/> Play prompt{/if}
        </button>
      {/if}
      {#each languages as lang}
        {const selected=$derived(chosen(lang))}
        <select class="select select-sm w-44 max-w-full" aria-label="{label} voice{languages.length>1?' '+lang:''}" value={choices[lang]||''} onchange={e=>selectVoice(lang,e.currentTarget.value)}>
          <option value="">Auto · {selected && !choices[lang]?selected.lang+' · '+selected.name:lang}</option>
          {#if endpoint && neural[lang]}<option value="local-ai">Local AI · {neural[lang]}</option>{/if}
          {#each voices as v}<option value={v.voiceURI}>{v.lang} · {v.name}</option>{/each}
        </select>
      {/each}
      <select class="select select-sm w-20" aria-label="{label} speed" bind:value={rate} onchange={stop}>
        {#each [0.65,0.8,1,1.2] as speed}<option value={speed}>{speed}×</option>{/each}
      </select>
      {#if example}<label class="flex items-center gap-2 text-xs"><input type="checkbox" class="checkbox checkbox-xs" bind:checked={full}/>Include example</label>{/if}
      {#if !ready && plan.length}<p class="w-full text-xs">No matching voice. Choose or install a local voice.</p>{/if}
      {#if languages.some(lang=>local(lang))}<p class="w-full text-xs">Local AI sends the selected phrases to {endpoint} on this device.</p>{/if}
      <Pronunciation/>
      {#if error}<p role="alert">{error}</p>{/if}
    </div>
  {/if}
{/if}
