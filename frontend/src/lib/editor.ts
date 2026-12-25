// Canonicalize browser editing markup before it reaches a note or an Anki field.
export function serialize(root:Node):string {
  let result='';
  for (const node of root.childNodes) {
    if (node.nodeType===Node.TEXT_NODE) result+=node.textContent?.replaceAll('\u00a0',' ') ?? '';
    if (!(node instanceof HTMLElement)) continue;
    const tag=node.tagName.toLowerCase();
    if (tag==='br') { result+='\n'; continue; }
    if (tag==='audio') {
      const src=node.getAttribute('src') ?? '';
      if (/^data:audio\/(?:mpeg|wav|ogg);base64,[a-z0-9+/]+=*$/i.test(src)) result+='<audio controls src="'+src+'"></audio>';
      continue;
    }
    if (tag==='img') {
      const src=node.getAttribute('src') ?? '';
      if (/^data:image\/(?:jpeg|png|webp);base64,[a-z0-9+/]+=*$/i.test(src)) result+='<img src="'+src+'">';
      continue;
    }
    let body=serialize(node);
    if (tag==='div'||tag==='p') {
      if (result && !result.endsWith('\n')) result+='\n';
      if (node.nextSibling && !body.endsWith('\n')) body+='\n';
    }
    if (/^(ul|ol|li|table|thead|tbody|tr|td|th)$/.test(tag)) body='<'+tag+'>'+body+'</'+tag+'>';
    if (tag==='b'||tag==='strong'||node.style.fontWeight==='bold') body='<b>'+body+'</b>';
    if (tag==='i'||tag==='em'||node.style.fontStyle==='italic') body='<i>'+body+'</i>';
    const color=node.style.color || node.getAttribute('color') || '';
    const rgb=color.match(/^rgb\((\d+), (\d+), (\d+)\)$/);
    const hex=rgb?'#'+rgb.slice(1).map(n=>Number(n).toString(16).padStart(2,'0')).join(''):color;
    if (/^#[0-9a-f]{6}$/i.test(hex)) body='<span style="color:'+hex+'">'+body+'</span>';
    result+=body;
  }
  return result;
}

export async function pictureURL(file:File) {
  if (!['image/png','image/jpeg','image/webp'].includes(file.type) || file.size>10*1024*1024) throw Error();
  const bitmap=await createImageBitmap(file);
  const canvas=document.createElement('canvas');
  const scale=Math.min(1,1200/Math.max(bitmap.width,bitmap.height));
  canvas.width=Math.max(1,Math.round(bitmap.width*scale));
  canvas.height=Math.max(1,Math.round(bitmap.height*scale));
  const ctx=canvas.getContext('2d')!;
  ctx.fillStyle='white';
  ctx.fillRect(0,0,canvas.width,canvas.height);
  ctx.drawImage(bitmap,0,0,canvas.width,canvas.height);
  bitmap.close();
  const url=canvas.toDataURL('image/jpeg',.84);
  if (url.length>300000) throw Error();
  return url;
}

export async function picture(file:File) {
  return '<img src="'+await pictureURL(file)+'">';
}
