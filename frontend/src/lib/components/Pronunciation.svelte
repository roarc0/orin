<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import Mic from '@lucide/svelte/icons/mic';
  let player=$state<HTMLAudioElement>();
  let active=$state(false);
  let pending=$state(false);
  let clip=$state('');
  let error=$state('');
  let recorder:MediaRecorder|undefined;
  let timer:ReturnType<typeof setTimeout>;
  let disposed=false;

  function discard(){
    if(clip) URL.revokeObjectURL(clip);
    clip='';
  }
  function stop(){
    clearTimeout(timer);
    if(recorder?.state==='recording')recorder.stop();
    recorder?.stream.getTracks().forEach(track=>track.stop());
    active=false;
  }
  function interrupt(event:Event){
    if(player && (!(event instanceof CustomEvent) || event.detail!==player))player.pause();
    stop();
  }
  async function record(){
    pending=true;
    error='';
    let stream:MediaStream|undefined;
    try{
      stream=await navigator.mediaDevices.getUserMedia({audio:true});
      if(disposed){stream.getTracks().forEach(track=>track.stop());return}
      window.dispatchEvent(new Event('orin-playback'));
      recorder=new MediaRecorder(stream);
      recorder.ondataavailable=event=>{
        if(!disposed && event.data.size){
          discard();
          clip=URL.createObjectURL(event.data);
        }
      };
      recorder.onerror=()=>{stop();error='Recording interrupted.'};
      recorder.start();
      active=true;
      timer=setTimeout(stop,15000);
    }catch{
      stream?.getTracks().forEach(track=>track.stop());
      error='Microphone unavailable. Check your browser permissions.';
    }finally{pending=false}
  }
  onMount(()=>{
    window.addEventListener('orin-playback',interrupt);
    return ()=>window.removeEventListener('orin-playback',interrupt);
  });
  onDestroy(()=>{disposed=true;stop();discard()});
</script>

{#if typeof MediaRecorder!=='undefined' && typeof navigator.mediaDevices?.getUserMedia==='function'}
  <div class="flex w-full flex-wrap items-center justify-center gap-2 text-xs">
    <button class="btn btn-ghost btn-sm" disabled={pending} onclick={()=>active?stop():record()}>
      <Mic size={15}/>{active?'Stop recording':pending?'Connecting…':'Record yourself'}
    </button>
    {#if clip && !active}
      <audio controls bind:this={player} src={clip} aria-label="Your pronunciation" class="h-10 max-w-full"
        onplay={e=>window.dispatchEvent(new CustomEvent('orin-playback',{detail:e.currentTarget}))}></audio>
      <button class="link" onclick={discard}>Discard</button>
    {:else}<span class="text-base-content/65">15s · stays on this device</span>{/if}
    {#if error}<p role="alert">{error}</p>{/if}
  </div>
{/if}
