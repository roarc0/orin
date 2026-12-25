import { Rating } from '$api/review/v1/review_pb.js';

export function swipe(revealed:boolean, grade:(r:Rating)=>void) {
  return (node:HTMLElement) => {
    if (!revealed) return;
    let origin:Touch|undefined;
    function start(e:TouchEvent) {
      origin = e.touches.length===1 && !(e.target as Element).closest('button,input,select,a,audio,dialog,summary,table,[contenteditable]') ? e.touches[0] : undefined;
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
