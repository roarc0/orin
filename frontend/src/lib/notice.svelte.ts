export const notice=$state({message:'',failed:false});
let timer:ReturnType<typeof setTimeout>;
export function notify(message:string,failed=false){
  clearTimeout(timer);
  notice.message=message;
  notice.failed=failed;
  timer=setTimeout(()=>notice.message='',failed?8000:3000);
}
