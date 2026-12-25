<script lang="ts">
  import {userClient} from '#lib/api/client.ts';
  import {saveFile} from '#lib/download.ts';
  let {id,google}:{id:string;google:boolean}=$props();
  let dialog:HTMLDialogElement;
  let days=$state(0),revision=$state(-1),confirmation=$state(''),busy=$state(false),message=$state(''),error=$state('');
  export async function open(){
    confirmation=message=error='';revision=-1;
    dialog.showModal();
    try{
      const r=await userClient.syncProgress({slot:'retention'});
      days=JSON.parse(r.payload||'{}').days||0;revision=r.revision;
    }catch{error='Could not load retention. Close and reopen to retry.'}
  }
  async function run(action:'save'|'export'|'delete'){
    busy=true;message=error='';
    try{
      if(action==='save'){
        const r=await userClient.syncProgress({slot:'retention',payload:JSON.stringify({days}),revision});
        revision=r.revision;message='History setting saved.';
      }else if(action==='export'){
        const r=await userClient.accountData({});
        saveFile(r.json,'orin-account.json','application/json');message='Download started.';
      }else if(google && confirmation===id){
        await userClient.deleteAccount({confirmAccountId:confirmation});
        location.replace('/login');
      }
    }catch{error='Could not confirm the change. Reopen this panel to check your account.'}
    finally{busy=false}
  }
</script>
<dialog class="modal" bind:this={dialog} aria-label="Privacy and data" oncancel={e=>busy&&e.preventDefault()}>
  <fieldset class="modal-box space-y-4 text-sm" disabled={busy}>
    <div class="flex items-center justify-between"><h2 class="text-lg font-semibold">Privacy and data</h2><button class="btn btn-sm btn-ghost" onclick={()=>dialog.close()}>Close</button></div>
    <p>Download your profile, study history, decks, saved documents and Agent conversations. Keep this private. Use Transfer for a restorable backup.</p>
    <button class="btn btn-sm btn-soft" onclick={()=>run('export')}>Download my data</button>
    <h3 class="font-semibold">Agent history</h3>
    <p>If you set a limit, completed, failed and cancelled jobs older than that limit and their drafts are permanently removed within an hour. Saved documents and approved notes remain.</p>
    <div class="flex gap-2">
      <select class="select select-sm" aria-label="Keep Agent history" disabled={revision<0} bind:value={days}>
        <option value={0}>Keep indefinitely</option><option value={30}>Keep 30 days</option><option value={90}>Keep 90 days</option>
      </select>
      <button class="btn btn-sm btn-primary" disabled={revision<0} onclick={()=>run('save')}>Save</button>
    </div>
    {#if google}
      <details class="space-y-3 border-t border-base-300 pt-3">
        <summary class="cursor-pointer font-semibold text-error">Delete account</summary>
        <p>Permanently delete this Orin account, its library and Agent data, and end all sessions. Device downloads and previous backups remain. Signing in again creates an empty account.</p>
        <label>Enter your account ID to confirm · <code>{id}</code><input class="input mt-2 w-full" autocomplete="off" bind:value={confirmation}/></label>
        <button class="btn btn-error btn-sm" disabled={!id||confirmation!==id} onclick={()=>run('delete')}>Permanently delete my account</button>
      </details>
    {/if}
    <p role="status">{busy?'Working…':message}</p>
    {#if error}<p role="alert">{error}</p>{/if}
  </fieldset>
</dialog>
