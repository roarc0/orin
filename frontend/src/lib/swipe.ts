import { Rating } from '$api/review/v1/review_pb.js';

export function swipe(revealed:boolean, grade:(r:Rating)=>void, reveal:()=>void) {
  return (node:HTMLElement) => {
    const interactive='button,input,select,textarea,a,audio,dialog,summary,table,label,[contenteditable]';
    if (!revealed) {
      function tap(e:MouseEvent) {
        if (e.detail===1 && !(e.target as Element).closest(interactive) && !window.getSelection()?.toString()) reveal();
      }
      node.addEventListener('click',tap);
      return ()=>node.removeEventListener('click',tap);
    }
    let origin:Touch|undefined;
    function start(e:TouchEvent) {
      origin = e.touches.length===1 && !(e.target as Element).closest(interactive) ? e.touches[0] : undefined;
    }
    function end(e:TouchEvent) {
      if (!origin || e.touches.length || window.getSelection()?.toString()) return;
      const t=e.changedTouches[0], dx=t.clientX-origin.clientX;
      if (Math.abs(dx)>100 && Math.abs(t.clientY-origin.clientY)<40) grade(dx<0?Rating.AGAIN:Rating.GOOD);
      origin=undefined;
    }
    node.addEventListener('touchstart',start,{passive:true});
    node.addEventListener('touchend',end);
    return () => {node.removeEventListener('touchstart',start); node.removeEventListener('touchend',end);};
  };
}
